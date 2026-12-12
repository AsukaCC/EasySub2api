package service

import (
	"bytes"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/AsukaCC/EasySub2api/internal/pkg/openai"
)

var codexToolCapabilityFields = []string{
	"service_tiers",
	"supports_search_tool", "apply_patch_tool_type", "comp_hash", "tool_mode", "use_responses_lite",
}

func applyCodexToolCapabilities(dst, src map[string]json.RawMessage, overwrite bool) bool {
	changed := false
	for _, field := range codexToolCapabilityFields {
		value := bytes.TrimSpace(src[field])
		if field == "service_tiers" && bytes.Equal(value, []byte("null")) {
			value = []byte("[]")
		}
		if len(value) == 0 {
			continue
		}
		if !bytes.Equal(value, []byte("null")) {
			if field == "service_tiers" {
				var tiers []configuredCodexServiceTier
				if json.Unmarshal(value, &tiers) != nil {
					continue
				}
			} else if field == "supports_search_tool" || field == "use_responses_lite" {
				if !bytes.Equal(value, []byte("true")) && !bytes.Equal(value, []byte("false")) {
					continue
				}
			} else {
				var text string
				if json.Unmarshal(value, &text) != nil {
					continue
				}
			}
		}
		current, exists := dst[field]
		if (exists && !overwrite) || bytes.Equal(current, value) {
			continue
		}
		dst[field] = append(json.RawMessage(nil), value...)
		changed = true
	}
	return changed
}

func accountCodexToolCapabilities(account *Account, modelID string) map[string]json.RawMessage {
	capabilities := make(map[string]json.RawMessage)
	if account == nil {
		return capabilities
	}
	if metadata, ok := account.GetUpstreamModelMetadata(modelID); ok {
		applyCodexToolCapabilities(capabilities, metadata.CodexToolCapabilities, true)
	}
	if account.IsOpenAI() && shouldForwardOpenAIResponsesViaRawChatCompletions(account) {
		applyCodexToolCapabilities(capabilities, map[string]json.RawMessage{"supports_search_tool": json.RawMessage("true")}, false)
	}
	baseURL := strings.TrimSpace(account.GetCredential("base_url"))
	if baseURL == "" {
		baseURL = account.GetOpenAIBaseURL()
	}
	parsed, err := url.Parse(baseURL)
	official := err == nil && (strings.EqualFold(parsed.Hostname(), "api.openai.com") ||
		(account.IsOpenAIOAuth() && strings.EqualFold(parsed.Hostname(), "chatgpt.com")))
	if account.IsOpenAI() && (isOpenAIGPT6AstraModel(modelID) || openai.IsGPT63Astra(modelID)) && official {
		defaults := map[string]json.RawMessage{
			"supports_search_tool":  json.RawMessage("true"),
			"apply_patch_tool_type": json.RawMessage(`"freeform"`),
			"comp_hash":             json.RawMessage(`"3000"`),
			"tool_mode":             json.RawMessage("null"),
			"use_responses_lite":    json.RawMessage("false"),
		}
		if account.IsOpenAIOAuth() {
			defaults["tool_mode"] = json.RawMessage(`"code_mode_only"`)
			defaults["use_responses_lite"] = json.RawMessage("true")
		}
		applyCodexToolCapabilities(capabilities, defaults, false)
	}
	if account.IsOpenAIApiKey() {
		if isOfficialOpenAIModelsBaseURL(baseURL) && isOpenAIGPT6AstraModel(modelID) {
			tiers := configuredCodexServiceTiersForModel(modelID)
			if encoded, marshalErr := json.Marshal(tiers); marshalErr == nil {
				applyCodexToolCapabilities(capabilities, map[string]json.RawMessage{"service_tiers": encoded}, false)
			}
		}
		target := modelID
		if isOpenAIGPT6AstraModel(target) || openai.IsGPT63Astra(target) {
			target = "gpt-6-astra"
		} else if normalizeKnownOpenAICodexModel(target) == "gpt-6.1-sol" {
			target = "gpt-6.1-sol"
		} else if base := openAIGPT6SolLunaBaseModel(target); base != "" {
			target = base
		}
		if _, disabled := apiKeyCodexModelsWithoutResponsesLite[target]; disabled {
			capabilities["use_responses_lite"] = json.RawMessage("false")
		}
	}
	return capabilities
}

func groupCodexModelMetadata(
	platform string,
	modelID string,
	accounts []Account,
	compositeRoutes []CompositeModelRoute,
	compositeRoutesAvailable bool,
) (codexModelMetadataOverride, bool) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return codexModelMetadataOverride{}, false
	}
	upstreamModel := modelID
	if platform == PlatformComposite {
		var resolved bool
		platform, upstreamModel, resolved = resolveCodexCompositeModelTarget(
			modelID,
			accounts,
			compositeRoutes,
			compositeRoutesAvailable,
		)
		if !resolved {
			if codexExplicitModelTargetsConflict(accounts, modelID) {
				return codexModelMetadataOverride{
					reasoningConflict:       true,
					inputModalitiesConflict: true,
				}, true
			}
			return codexModelMetadataOverride{}, false
		}
	}
	if !isConcreteRequestPlatform(platform) {
		return codexModelMetadataOverride{}, false
	}

	explicitClaims := false
	if upstreamModel == modelID {
		for _, account := range accounts {
			if account.Platform == platform && codexExplicitModelMappingClaims(account, modelID) {
				explicitClaims = true
				break
			}
		}
	}
	explicitTargetsConflict := explicitClaims && codexExplicitModelTargetsConflictForPlatform(accounts, platform, modelID)
	publicAlias := upstreamModel != modelID
	candidates := make([]UpstreamModelMetadata, 0)
	missingMetadata := false
	disableAstraAudio := false
	for i := range accounts {
		account := &accounts[i]
		if account.Platform != platform {
			continue
		}
		var lookupModel string
		if explicitClaims {
			if !codexExplicitModelMappingClaims(*account, modelID) {
				continue
			}
			lookupModel = account.GetMappedModel(modelID)
		} else {
			if !account.IsModelSupported(upstreamModel) {
				continue
			}
			lookupModel = account.GetMappedModel(upstreamModel)
		}
		if strings.TrimSpace(lookupModel) != modelID {
			publicAlias = true
		}
		metadata, ok := account.GetUpstreamModelMetadata(lookupModel)
		if openai.IsGPT63Astra(lookupModel) && !account.IsOpenAIOAuthLike() && !isOfficialOpenAIModelsBaseURL(account.GetOpenAIBaseURL()) && !slices.Contains(normalizeCodexInputModalities(metadata.InputModalities), "audio") {
			disableAstraAudio = true
		}
		if !ok {
			if explicitTargetsConflict {
				return codexModelMetadataOverride{
					reasoningConflict:       true,
					inputModalitiesConflict: true,
				}, true
			}
			missingMetadata = true
		}
		metadata.CodexToolCapabilities = accountCodexToolCapabilities(account, lookupModel)
		candidates = append(candidates, metadata)
	}
	if len(candidates) == 0 {
		return codexModelMetadataOverride{}, false
	}
	metadata := intersectUpstreamModelMetadata(modelID, candidates)
	if missingMetadata {
		metadata = codexModelMetadataOverride{UpstreamModelMetadata: UpstreamModelMetadata{
			CodexToolCapabilities: metadata.CodexToolCapabilities,
		}}
	}
	metadata.disableAstraAudio = disableAstraAudio
	if publicAlias {
		metadata.DisplayName = modelID
		metadata.Description = configuredCodexCustomDescription
	}
	return metadata, true
}

func codexExplicitModelTargetsConflict(accounts []Account, modelID string) bool {
	targets := make(map[string]struct{})
	for i := range accounts {
		account := &accounts[i]
		mappedModel, matched := account.ResolveMappedModel(modelID)
		mappedModel = strings.TrimSpace(mappedModel)
		if !matched || mappedModel == "" {
			continue
		}
		targets[strings.TrimSpace(account.Platform)+"\x00"+mappedModel] = struct{}{}
	}
	return len(targets) > 1
}

func codexExplicitModelTargetsConflictForPlatform(accounts []Account, platform, modelID string) bool {
	targets := make(map[string]struct{})
	for i := range accounts {
		account := &accounts[i]
		if account.Platform != platform {
			continue
		}
		mappedModel, matched := account.ResolveMappedModel(modelID)
		mappedModel = strings.TrimSpace(mappedModel)
		if !matched || mappedModel == "" {
			continue
		}
		targets[mappedModel] = struct{}{}
	}
	return len(targets) > 1
}

func intersectUpstreamModelMetadata(modelID string, candidates []UpstreamModelMetadata) codexModelMetadataOverride {
	result := codexModelMetadataOverride{UpstreamModelMetadata: UpstreamModelMetadata{ID: strings.TrimSpace(modelID)}}
	result.CodexToolCapabilities = make(map[string]json.RawMessage)
	for _, field := range codexToolCapabilityFields {
		value := bytes.TrimSpace(candidates[0].CodexToolCapabilities[field])
		shared := len(value) > 0
		declared := shared
		for _, candidate := range candidates[1:] {
			declared = declared || len(candidate.CodexToolCapabilities[field]) > 0
			if !bytes.Equal(value, bytes.TrimSpace(candidate.CodexToolCapabilities[field])) {
				shared = false
			}
		}
		if shared {
			result.CodexToolCapabilities[field] = append(json.RawMessage(nil), value...)
		} else if declared {
			fallback := json.RawMessage("null")
			if field == "service_tiers" {
				fallback = json.RawMessage("[]")
			}
			if field == "supports_search_tool" || field == "use_responses_lite" {
				fallback = json.RawMessage("false")
			}
			result.CodexToolCapabilities[field] = fallback
		}
	}
	for _, candidate := range candidates {
		if result.DisplayName == "" && strings.TrimSpace(candidate.DisplayName) != "" {
			result.DisplayName = strings.TrimSpace(candidate.DisplayName)
		}
		if result.Description == "" && strings.TrimSpace(candidate.Description) != "" {
			result.Description = strings.TrimSpace(candidate.Description)
		}
	}

	reasoningKnown := true
	reasoningValue := false
	for i, candidate := range candidates {
		if candidate.Reasoning == nil {
			reasoningKnown = false
			break
		}
		if i == 0 {
			reasoningValue = *candidate.Reasoning
			continue
		}
		if reasoningValue != *candidate.Reasoning {
			reasoningKnown = false
			result.reasoningConflict = true
			break
		}
	}
	if reasoningKnown {
		result.Reasoning = &reasoningValue
		if reasoningValue {
			levels := normalizeReasoningLevels(candidates[0].SupportedReasoningLevels)
			for _, candidate := range candidates[1:] {
				levels = intersectOrderedStrings(levels, normalizeReasoningLevels(candidate.SupportedReasoningLevels))
			}
			result.SupportedReasoningLevels = levels
			if len(levels) == 0 {
				result.reasoningConflict = true
			} else {
				sharedDefault := normalizeReasoningLevel(candidates[0].DefaultReasoningLevel)
				for _, candidate := range candidates[1:] {
					if normalizeReasoningLevel(candidate.DefaultReasoningLevel) != sharedDefault {
						sharedDefault = ""
						break
					}
				}
				if !stringSliceContains(levels, sharedDefault) {
					sharedDefault = levels[0]
				}
				result.DefaultReasoningLevel = sharedDefault
			}
		}
	}

	modalitiesKnown := true
	modalities := normalizeCodexInputModalities(candidates[0].InputModalities)
	if len(modalities) == 0 {
		modalitiesKnown = false
	}
	for _, candidate := range candidates[1:] {
		candidateModalities := normalizeCodexInputModalities(candidate.InputModalities)
		if len(candidateModalities) == 0 {
			modalitiesKnown = false
			break
		}
		modalities = intersectOrderedStrings(modalities, candidateModalities)
	}
	if modalitiesKnown && len(modalities) > 0 {
		result.InputModalities = modalities
	} else if modalitiesKnown {
		result.inputModalitiesConflict = true
	}

	contextKnown := true
	for i, candidate := range candidates {
		if candidate.ContextWindow <= 0 {
			contextKnown = false
			break
		}
		if i == 0 || candidate.ContextWindow < result.ContextWindow {
			result.ContextWindow = candidate.ContextWindow
		}
	}
	if !contextKnown {
		result.ContextWindow = 0
	}
	for i, candidate := range candidates {
		maximum := candidate.MaxContextWindow
		if maximum <= 0 {
			maximum = candidate.ContextWindow
		}
		if maximum <= 0 {
			result.MaxContextWindow = 0
			break
		}
		if i == 0 || maximum < result.MaxContextWindow {
			result.MaxContextWindow = maximum
		}
	}
	return result
}

func applyUpstreamModelMetadataToCodexDescriptor(descriptor *configuredCodexModelDescriptor, metadata codexModelMetadataOverride) {
	if descriptor == nil {
		return
	}
	if strings.TrimSpace(metadata.DisplayName) != "" {
		descriptor.DisplayName = strings.TrimSpace(metadata.DisplayName)
	}
	if strings.TrimSpace(metadata.Description) != "" {
		descriptor.Description = strings.TrimSpace(metadata.Description)
	}
	if metadata.reasoningConflict {
		descriptor.DefaultReasoningLevel = nil
		descriptor.SupportedReasoningLevels = []configuredCodexReasoningLevel{}
	} else if metadata.Reasoning != nil && !*metadata.Reasoning {
		none := "none"
		descriptor.DefaultReasoningLevel = &none
		descriptor.SupportedReasoningLevels = []configuredCodexReasoningLevel{{Effort: "none", Description: configuredCodexReasoningLevelDescription("none")}}
	} else if metadata.Reasoning != nil && *metadata.Reasoning {
		levels := normalizeReasoningLevels(metadata.SupportedReasoningLevels)
		if len(levels) == 0 {
			descriptor.DefaultReasoningLevel = nil
			descriptor.SupportedReasoningLevels = []configuredCodexReasoningLevel{}
		} else {
			defaultLevel := normalizeReasoningLevel(metadata.DefaultReasoningLevel)
			if !stringSliceContains(levels, defaultLevel) {
				defaultLevel = levels[0]
			}
			descriptor.DefaultReasoningLevel = &defaultLevel
			descriptor.SupportedReasoningLevels = make([]configuredCodexReasoningLevel, 0, len(levels))
			for _, level := range levels {
				descriptor.SupportedReasoningLevels = append(descriptor.SupportedReasoningLevels, configuredCodexReasoningLevel{Effort: level, Description: configuredCodexReasoningLevelDescription(level)})
			}
		}
	}
	if metadata.inputModalitiesConflict {
		descriptor.InputModalities = []string{"text"}
	} else if modalities := normalizeCodexInputModalities(metadata.InputModalities); len(modalities) > 0 {
		descriptor.InputModalities = modalities
	}
	if metadata.ContextWindow > 0 {
		descriptor.ContextWindow = metadata.ContextWindow
		descriptor.MaxContextWindow = metadata.ContextWindow
	}
	if metadata.MaxContextWindow > 0 {
		descriptor.MaxContextWindow = metadata.MaxContextWindow
		descriptor.ContextWindow = min(descriptor.ContextWindow, metadata.MaxContextWindow)
	}
	for field, value := range metadata.CodexToolCapabilities {
		switch field {
		case "supports_search_tool":
			_ = json.Unmarshal(value, &descriptor.SupportsSearchTool)
		case "apply_patch_tool_type":
			var text string
			if json.Unmarshal(value, &text) == nil {
				descriptor.ApplyPatchToolType = &text
			}
		case "comp_hash", "tool_mode":
			var text string
			if json.Unmarshal(value, &text) == nil {
				if field == "comp_hash" {
					descriptor.CompHash = text
				} else {
					descriptor.ToolMode = text
				}
			}
		case "use_responses_lite":
			_ = json.Unmarshal(value, &descriptor.UseResponsesLite)
		}
	}
	enforceGPT6AstraCodexDescriptor(descriptor, metadata.ID)
	if normalizeKnownOpenAICodexModel(metadata.ID) == "gpt-6.1-sol" || normalizeKnownOpenAICodexModel(descriptor.Slug) == "gpt-6.1-sol" {
		// Generic upstream metadata must not advertise disabled reasoning for Sol.
		baseline := newConfiguredCodexModelDescriptor("gpt-6.1-sol")
		descriptor.DefaultReasoningLevel = baseline.DefaultReasoningLevel
		descriptor.SupportedReasoningLevels = baseline.SupportedReasoningLevels
		if metadata.ContextWindow <= 0 && metadata.MaxContextWindow <= 0 {
			descriptor.ContextWindow = baseline.ContextWindow
			descriptor.MaxContextWindow = baseline.MaxContextWindow
		}
		descriptor.InputModalities = baseline.InputModalities
	}
}

var astra63Descriptor = func() configuredCodexModelDescriptor {
	var d configuredCodexModelDescriptor
	if err := json.Unmarshal(openai.CodexGPT63AstraMetadata, &d); err != nil {
		panic(err)
	}
	d.officialMetadata = openai.CodexGPT63AstraMetadata
	return d
}()

// Restore the model contract after merging potentially stale relay metadata.
func enforceGPT6AstraCodexDescriptor(descriptor *configuredCodexModelDescriptor, modelID string) {
	if descriptor == nil {
		return
	}
	modelID = strings.TrimSpace(modelID)
	if openai.IsGPT63Astra(modelID) || openai.IsGPT63Astra(descriptor.Slug) {
		descriptor.DefaultReasoningLevel = astra63Descriptor.DefaultReasoningLevel
		descriptor.SupportedReasoningLevels = astra63Descriptor.SupportedReasoningLevels
		descriptor.ContextWindow = astra63Descriptor.ContextWindow
		descriptor.MaxContextWindow = astra63Descriptor.MaxContextWindow
		descriptor.InputModalities = astra63Descriptor.InputModalities
		descriptor.ModelMessages = astra63Descriptor.ModelMessages
		descriptor.ServiceTiers = astra63Descriptor.ServiceTiers
		return
	}
	if openai.IsGPT62Or63ModelSpelling(modelID) || openai.IsGPT62Or63ModelSpelling(descriptor.Slug) {
		level := "medium"
		descriptor.DefaultReasoningLevel = &level
		descriptor.SupportedReasoningLevels = reasoningLevels("low", "medium", "high", "xhigh", "max")
		descriptor.ContextWindow, descriptor.MaxContextWindow = 1_050_000, 1_050_000
		descriptor.InputModalities = []string{"text", "image"}
		tierModel := modelID
		if !openai.IsGPT62Or63ModelSpelling(tierModel) {
			tierModel = descriptor.Slug
		}
		descriptor.ServiceTiers = configuredCodexServiceTiersForModel(tierModel)
		return
	}
	if !isOpenAIGPT6AstraModel(modelID) && !isOpenAIGPT6AstraModel(descriptor.Slug) {
		return
	}

	defaultLevel := "medium"
	descriptor.DefaultReasoningLevel = &defaultLevel
	descriptor.SupportedReasoningLevels = reasoningLevels("low", "medium", "high", "xhigh", "max")
	descriptor.ContextWindow = configuredCodexGPT6AstraContext
	descriptor.MaxContextWindow = configuredCodexGPT6AstraContext
	descriptor.InputModalities = []string{"text", "image"}

	tierModel := modelID
	if !isOpenAIGPT6AstraModel(tierModel) {
		tierModel = descriptor.Slug
	}
	descriptor.ServiceTiers = configuredCodexServiceTiersForModel(tierModel)
}

func configuredCodexReasoningLevelDescription(level string) string {
	switch level {
	case "none":
		return "Use the model's default behavior without configurable reasoning"
	case "minimal":
		return "Minimal reasoning for the fastest responses"
	case "low":
		return "Fast responses with lighter reasoning"
	case "medium":
		return "Balanced reasoning for most coding tasks"
	case "high":
		return "Greater reasoning depth for coding and agent tasks"
	case "xhigh":
		return "Extra-high reasoning depth for difficult tasks"
	case "max":
		return "Maximum reasoning depth for complex tasks"
	default:
		return "Reasoning effort supported by the upstream model"
	}
}

func intersectOrderedStrings(left, right []string) []string {
	rightSet := make(map[string]struct{}, len(right))
	for _, value := range right {
		rightSet[value] = struct{}{}
	}
	intersection := make([]string, 0, len(left))
	for _, value := range left {
		if _, ok := rightSet[value]; ok {
			intersection = append(intersection, value)
		}
	}
	return intersection
}

func stringSliceContains(values []string, target string) bool {
	if target == "" {
		return false
	}
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
