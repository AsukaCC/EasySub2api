package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/AsukaCC/EasySub2api/internal/pkg/ctxkey"
	"github.com/AsukaCC/EasySub2api/internal/pkg/openai"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"net/http"
	"strings"
)

// 新模型默认保留 max。只匹配明确的旧型号及其已知后缀，避免把相似名称误判为旧模型。
func usesLegacyOpenAIMaxEffort(model string) bool {
	if strings.HasPrefix(strings.ToLower(lastOpenAIModelSegment(model)), "deepseek-") {
		return true
	}
	id := strings.TrimSuffix(canonicalizeOpenAIModelAliasSpelling(model), "-openai-compact")
	if i := strings.LastIndexByte(id, '-'); i >= 0 && normalizeReasoningEffortMappingSource(id[i+1:]) != "" {
		id = id[:i]
	}
	if n := len(id); n > 11 && id[n-11] == '-' && isCodexDateSuffix(id[n-10:]) {
		id = id[:n-11]
	}
	switch id {
	case "gpt-5", "gpt-5-mini", "gpt-5-nano", "gpt-5-codex", "codex-mini-latest",
		"gpt-5.1", "gpt-5.1-codex", "gpt-5.1-codex-mini",
		"gpt-5.2", "gpt-5.2-codex", "gpt-5.2-pro",
		"gpt-5.3", "gpt-5.3-codex", "gpt-5.3-codex-spark",
		"gpt-5.4", "gpt-5.4-mini", "gpt-5.4-nano", "gpt-5.4-pro", "gpt-5.4-chat-latest",
		"gpt-5.5", "gpt-5.5-pro":
		return true
	default:
		return false
	}
}

func normalizeAstraSampling(body []byte, model string) ([]byte, bool, error) {
	if !openai.IsGPT63Astra(model) {
		return body, false, nil
	}
	out := body
	changed := false
	for _, key := range []string{"temperature", "top_p", "top_logprobs", "logprobs"} {
		if !gjson.GetBytes(out, key).Exists() {
			continue
		}
		var err error
		out, err = sjson.DeleteBytes(out, key)
		if err != nil {
			return body, false, fmt.Errorf("remove GPT-6 sampling parameter %s: %w", key, err)
		}
		changed = true
	}
	if include := gjson.GetBytes(out, "include"); include.IsArray() {
		items := include.Array()
		for i := len(items) - 1; i >= 0; i-- {
			if items[i].String() != "message.output_text.logprobs" {
				continue
			}
			var err error
			out, err = sjson.DeleteBytes(out, fmt.Sprintf("include.%d", i))
			if err != nil {
				return body, false, fmt.Errorf("remove GPT-6 logprobs include: %w", err)
			}
			changed = true
		}
	}
	return out, changed, nil
}

// The client model has already selected any mappings. Recheck just the ceiling
// after routing so a public alias cannot bypass the upstream model contract.
func prepareAstraRequest(ctx context.Context, body []byte, model string, hooks *OpenAIWSIngressHooks) ([]byte, error) {
	if !openai.IsGPT63Astra(model) {
		return body, nil
	}
	if err := validateGPT61RawEffort(body, model); err != nil {
		return body, err
	}
	policy, ok := ctx.Value(openAIReasoningEffortPolicyContextKey{}).(openAIReasoningEffortPolicy)
	if !ok {
		if group, _ := ctx.Value(ctxkey.Group).(*Group); group != nil {
			policy.maxEffort, policy.overLimit = group.MaxReasoningEffort, group.MaxReasoningEffortOverLimit
		}
	}
	if hooks != nil && hooks.MaxReasoningEffort != "" {
		policy.maxEffort, policy.overLimit = hooks.MaxReasoningEffort, hooks.MaxReasoningEffortOverLimit
	}
	updated, _, err := ApplyOpenAIReasoningEffortPolicyForModel(body, policy.maxEffort, nil, policy.overLimit, model)
	if err != nil {
		return body, err
	}
	updated, _, err = normalizeAstraSampling(updated, model)
	return updated, err
}

func writeAstraPolicyError(c *gin.Context, err error) {
	status, kind := http.StatusBadRequest, "invalid_request_error"
	var limit *ReasoningEffortOverLimitError
	if errors.As(err, &limit) {
		status, kind = http.StatusForbidden, "permission_error"
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
	}
	if openAICompactClientWantsStream(c) && c.Writer.Written() {
		writeOpenAICompactSSEFailureMessage(c, status, kind, err.Error())
		return
	}
	writeChatCompletionsError(c, status, kind, err.Error())
}
