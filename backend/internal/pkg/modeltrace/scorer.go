package modeltrace

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/dop251/goja"
)

const Revision = "09a0ae5009d943aa6cb5dd3c914b83b7e70826ac"
const scoringTimeout = 30 * time.Second

//go:embed unified_bank.json
var bankJSON string

//go:embed fingerprint-core.js
var scorerJS string

// Only the pinned code is executed. The samples and bank are passed as data.
var scorerProgram = sync.OnceValues(func() (*goja.Program, error) {
	return goja.Compile("fingerprint-core.js", scorerJS+`
function scoreFingerprint(outputs, bank) {
  const result = analyzeGlobalOutputs(outputs, bank);
  return JSON.stringify({
    models: result.results,
    families: result.family_probabilities,
    unknown_probability: result.unknown_probability,
    decision: result.decision,
    accepted_model: result.accepted_model,
    reject_reason: result.reject_reason,
    used_outputs: result.used_outputs,
  });
}
`, true)
})

type fingerprintScorer struct {
	vm   *goja.Runtime
	run  goja.Callable
	bank goja.Value
}

// Keep one idle runtime so the normal path can reuse its decoded bank.
var idleScorer = make(chan *fingerprintScorer, 1)

func (s *fingerprintScorer) init() error {
	program, err := scorerProgram()
	if err != nil {
		return err
	}
	// The upstream decoder uses Buffer.from in Node. Provide only its base64
	// conversion here, backed by a typed array in this runtime.
	buffer := s.vm.NewObject()
	if err := buffer.Set("from", func(encoded, _ string) *goja.Object {
		bytes, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			panic(s.vm.NewGoError(err))
		}
		arr, err := s.vm.New(s.vm.Get("Uint8Array"), s.vm.ToValue(s.vm.NewArrayBuffer(bytes)))
		if err != nil {
			panic(s.vm.NewGoError(err))
		}
		return arr
	}); err != nil {
		return err
	}
	if err := s.vm.Set("Buffer", buffer); err != nil {
		return err
	}
	if _, err := s.vm.RunProgram(program); err != nil {
		return err
	}
	s.run, _ = goja.AssertFunction(s.vm.Get("scoreFingerprint"))
	jsonObject := s.vm.Get("JSON").ToObject(s.vm)
	parse, _ := goja.AssertFunction(jsonObject.Get("parse"))
	s.bank, err = parse(jsonObject, s.vm.ToValue(bankJSON))
	return err
}

// Analyze requires three valid outputs so a partial run never looks conclusive.
func Analyze(ctx context.Context, outputs [][]int) (*Result, error) {
	if len(outputs) != QueryCount {
		return nil, fmt.Errorf("three valid outputs required")
	}
	texts := make([]map[string]string, 0, QueryCount)
	for _, numbers := range outputs {
		if len(numbers) < 80 {
			return nil, fmt.Errorf("insufficient numbers")
		}
		text := make([]byte, 0, len(numbers)*4)
		for i, n := range numbers {
			if n < 1 || n > dimension {
				return nil, fmt.Errorf("number out of range")
			}
			if i > 0 {
				text = append(text, ',')
			}
			text = strconv.AppendInt(text, int64(n), 10)
		}
		texts = append(texts, map[string]string{"text": string(text)})
	}

	ctx, cancel := context.WithTimeout(ctx, scoringTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var scorer *fingerprintScorer
	select {
	case scorer = <-idleScorer:
	default:
		scorer = &fingerprintScorer{vm: goja.New()}
	}
	stop := context.AfterFunc(ctx, func() {
		scorer.vm.Interrupt(ctx.Err())
	})
	reusable := false
	defer func() {
		// If cancellation started, discard the runtime rather than racing an interrupt.
		if stop() && reusable {
			select {
			case idleScorer <- scorer:
			default:
			}
		}
	}()
	if scorer.run == nil {
		if err := scorer.init(); err != nil {
			return nil, fmt.Errorf("initialize ModelTrace: %w", err)
		}
	}
	value, err := scorer.run(goja.Undefined(), scorer.vm.ToValue(texts), scorer.bank)
	if err != nil {
		return nil, fmt.Errorf("score ModelTrace samples: %w", err)
	}
	var result struct {
		Result
		UsedOutputs int `json:"used_outputs"`
	}
	if err := json.Unmarshal([]byte(value.String()), &result); err != nil {
		return nil, fmt.Errorf("decode ModelTrace result: %w", err)
	}
	if result.UsedOutputs != QueryCount || len(result.Models) == 0 || result.UnknownProbability == nil ||
		(result.Decision != "accept" && result.Decision != "reject") {
		return nil, fmt.Errorf("incomplete ModelTrace result")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reusable = true
	result.Revision = Revision
	return &result.Result, nil
}
