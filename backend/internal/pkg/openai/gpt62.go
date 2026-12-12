package openai

import (
	"fmt"
	"strings"
	"time"
)

// GPT62Or63BaseModel recognizes published IDs and local effort/compact aliases.
func GPT62Or63BaseModel(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	if i := strings.LastIndexByte(model, '/'); i >= 0 {
		model = model[i+1:]
	}
	model = strings.Join(strings.Fields(strings.ReplaceAll(model, "_", "-")), "-")
	model = strings.ReplaceAll(model, "gpt63", "gpt-6.3")
	model = strings.ReplaceAll(model, "gpt6.3", "gpt-6.3")
	model = strings.ReplaceAll(model, "gpt62", "gpt-6.2")
	model = strings.ReplaceAll(model, "gpt6.2", "gpt-6.2")
	for _, base := range []string{"gpt-6.3-astra", "gpt-6.2-astra", "gpt-6.2-sol"} {
		if model == base {
			return base
		}
		if suffix, ok := strings.CutPrefix(model, base+"-"); ok {
			switch suffix {
			case "none", "minimal", "low", "medium", "high", "xhigh", "max", "openai-compact":
				return base
			default:
				if _, err := time.Parse("2006-01-02", suffix); err == nil {
					return base
				}
			}
		}
	}
	return ""
}

func IsGPT62Or63ModelSpelling(model string) bool { return GPT62Or63BaseModel(model) != "" }

func IsGPT63Astra(model string) bool { return GPT62Or63BaseModel(model) == "gpt-6.3-astra" }

// Keep dated snapshots on the wire, but resolve billing against the family ID.
func GPT62Or63ForwardModel(model string) string {
	base := GPT62Or63BaseModel(model)
	if base == "gpt-6.3-astra" {
		model = strings.TrimSpace(model)
		if len(model) > 11 && model[len(model)-11] == '-' {
			date := model[len(model)-10:]
			if _, err := time.Parse("2006-01-02", date); err == nil {
				return base + "-" + date
			}
		}
	}
	return base
}

func IsGPT62ModelSpelling(model string) bool {
	return strings.HasPrefix(GPT62Or63BaseModel(model), "gpt-6.2-")
}

func ValidateGPT62Or63ReasoningEffort(model, effort string) error {
	base := GPT62Or63BaseModel(model)
	if base == "" {
		return nil
	}
	canonical := strings.ToLower(strings.TrimSpace(model))
	canonical = strings.Join(strings.Fields(strings.ReplaceAll(canonical, "_", "-")), "-")
	for _, disabled := range []string{"none", "minimal"} {
		if strings.EqualFold(strings.TrimSpace(effort), disabled) || strings.HasSuffix(canonical, "-"+disabled) {
			return fmt.Errorf("%s does not support reasoning effort %q; use low, medium, high, xhigh or max", base, disabled)
		}
	}
	return nil
}
