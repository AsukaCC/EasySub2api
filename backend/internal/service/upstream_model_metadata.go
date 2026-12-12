package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/pkg/geminicli"
)

const (
	modelsDevRegistryURL                   = "https://models.dev/api.json"
	modelsDevRegistryTTL                   = 6 * time.Hour
	UpstreamModelMetadataExtraKey          = "upstream_model_metadata"
	UpstreamModelMetadataIncompleteCode    = "upstream_model_metadata_incomplete"
	UpstreamModelMetadataPartialCode       = "upstream_model_metadata_partial"
	upstreamModelMetadataIncompleteMessage = "Model IDs were synced, but capability metadata is incomplete."
)

// UpstreamModelMetadata is the normalized capability projection stored with an account.
type UpstreamModelMetadata struct {
	ID                       string                     `json:"id"`
	DisplayName              string                     `json:"display_name,omitempty"`
	Description              string                     `json:"description,omitempty"`
	Reasoning                *bool                      `json:"reasoning,omitempty"`
	DefaultReasoningLevel    string                     `json:"default_reasoning_level,omitempty"`
	SupportedReasoningLevels []string                   `json:"supported_reasoning_levels,omitempty"`
	InputModalities          []string                   `json:"input_modalities,omitempty"`
	ContextWindow            int64                      `json:"context_window,omitempty"`
	MaxContextWindow         int64                      `json:"max_context_window,omitempty"`
	MaxOutputTokens          int64                      `json:"max_output_tokens,omitempty"`
	CodexToolCapabilities    map[string]json.RawMessage `json:"codex_tool_capabilities,omitempty"`
}

// UpstreamModelMetadataSnapshot is replaced atomically only after a complete sync.
type UpstreamModelMetadataSnapshot struct {
	Source   string                           `json:"source"`
	SyncedAt string                           `json:"synced_at"`
	Models   map[string]UpstreamModelMetadata `json:"models"`
}

type UpstreamModelCatalog struct {
	DiscoverySource      string                           `json:"discovery_source,omitempty"`
	GrokModelDiagnostics *GrokModelDiagnostics            `json:"grok_model_diagnostics,omitempty"`
	Models               []string                         `json:"models"`
	Metadata             map[string]UpstreamModelMetadata `json:"metadata,omitempty"`
	Warnings             []UpstreamModelSyncWarning       `json:"warnings,omitempty"`
}

type UpstreamModelSyncWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type modelsDevProvider struct {
	ID     string                    `json:"id"`
	Name   string                    `json:"name"`
	API    string                    `json:"api"`
	Models map[string]modelsDevModel `json:"models"`
}

type modelsDevModel struct {
	ID               string                     `json:"id"`
	Name             string                     `json:"name"`
	Description      string                     `json:"description"`
	Reasoning        *bool                      `json:"reasoning"`
	ReasoningOptions []modelsDevReasoningOption `json:"reasoning_options"`
	Modalities       modelsDevModalities        `json:"modalities"`
	Limit            modelsDevLimit             `json:"limit"`
}

type modelsDevReasoningOption struct {
	Type   string `json:"type"`
	Values []any  `json:"values"`
}

type modelsDevModalities struct {
	Input  []string `json:"input"`
	Output []string `json:"output"`
}

type modelsDevLimit struct {
	Context int64 `json:"context"`
	Output  int64 `json:"output"`
}

type upstreamModelCapabilityEntry struct {
	upstreamModelEntry
	DisplayName              string                     `json:"display_name"`
	Description              string                     `json:"description"`
	Reasoning                *bool                      `json:"reasoning"`
	DefaultReasoningLevel    string                     `json:"default_reasoning_level"`
	SupportedReasoningLevels []json.RawMessage          `json:"supported_reasoning_levels"`
	ReasoningOptions         []modelsDevReasoningOption `json:"reasoning_options"`
	InputModalities          []string                   `json:"input_modalities"`
	Modalities               modelsDevModalities        `json:"modalities"`
	ContextWindow            int64                      `json:"context_window"`
	MaxContextWindow         int64                      `json:"max_context_window"`
	MaxOutputTokens          int64                      `json:"max_output_tokens"`
	Limit                    modelsDevLimit             `json:"limit"`
	CodexToolCapabilities    map[string]json.RawMessage `json:"codex_tool_capabilities"`
	SupportsSearchTool       json.RawMessage            `json:"supports_search_tool"`
	ApplyPatchToolType       json.RawMessage            `json:"apply_patch_tool_type"`
	CompHash                 json.RawMessage            `json:"comp_hash"`
	ToolMode                 json.RawMessage            `json:"tool_mode"`
	UseResponsesLite         json.RawMessage            `json:"use_responses_lite"`
}

func (a *Account) SetUpstreamModelMetadataSnapshot(snapshot UpstreamModelMetadataSnapshot) {
	if a == nil {
		return
	}
	if a.Extra == nil {
		a.Extra = make(map[string]any)
	}
	a.Extra[UpstreamModelMetadataExtraKey] = snapshot
}

func (a *Account) GetUpstreamModelMetadataSnapshot() *UpstreamModelMetadataSnapshot {
	if a == nil || a.Extra == nil {
		return nil
	}
	raw, ok := a.Extra[UpstreamModelMetadataExtraKey]
	if !ok || raw == nil {
		return nil
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var snapshot UpstreamModelMetadataSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil || len(snapshot.Models) == 0 {
		return nil
	}
	return &snapshot
}

func (a *Account) GetUpstreamModelMetadata(modelID string) (UpstreamModelMetadata, bool) {
	snapshot := a.GetUpstreamModelMetadataSnapshot()
	if snapshot == nil {
		return UpstreamModelMetadata{}, false
	}
	metadata, ok := snapshot.Models[strings.TrimSpace(modelID)]
	return metadata, ok
}

// SyncUpstreamModelCatalog returns model IDs and capabilities. A partial result is
// useful to the UI, but never replaces a previously complete stored snapshot.
func (s *AccountTestService) SyncUpstreamModelCatalog(ctx context.Context, account *Account) (*UpstreamModelCatalog, error) {
	fetched, err := s.fetchUpstreamModelListWithObservation(ctx, account)
	var models []string
	var body []byte
	var grokObservation *GrokCatalogObservation
	if fetched != nil {
		models, body, grokObservation = fetched.Models, fetched.Body, fetched.GrokObservation
	}
	liveListAvailable := err == nil
	if err != nil {
		configuredModels := configuredUpstreamModelsForCapabilitySync(account)
		if !upstreamModelListEndpointUnsupported(err) || len(configuredModels) == 0 {
			s.keepGrokCatalogFailure(ctx, account, grokObservation)
			return nil, err
		}
		if grokObservation != nil {
			grokObservation.Attempt.Status = grokCatalogStatusConfiguredFallback
			grokObservation.Attempt.ErrorCode = "http_error"
			grokObservation.Models = nil
		}
		models = configuredModels
		body = nil
		slog.Info("upstream model list endpoint unavailable; using configured models for capability sync",
			"account_id", upstreamModelSyncAccountID(account),
			"platform", upstreamModelSyncPlatform(account),
			"status_code", upstreamModelSyncStatusCode(err),
			"model_count", len(models),
		)
	}

	if saveErr := s.saveGrokCatalogObservation(ctx, account, grokObservation); saveErr != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to save upstream model catalog", saveErr)
	}
	if liveListAvailable && grokObservation != nil && account != nil && account.ID != "" {
		// An older request may finish after a newer successful observation. Its
		// capability enrichment must not replace the local discovery cache.
		if current := parseGrokObservedModels(account.Extra); current != nil &&
			current.SuccessStartedAt != grokObservation.Attempt.StartedAt {
			return nil, newUpstreamModelSyncConfigError("Model catalog changed during sync; reload the model list", nil)
		}
	}
	catalog := &UpstreamModelCatalog{
		Models:   models,
		Metadata: make(map[string]UpstreamModelMetadata),
	}
	if account != nil && account.IsGrok() {
		if liveListAvailable {
			catalog.DiscoverySource = "upstream"
		} else {
			catalog.DiscoverySource = "configured_fallback"
			catalog.Warnings = append(catalog.Warnings, UpstreamModelSyncWarning{
				Code:    "grok_model_catalog_configured_fallback",
				Message: "The upstream model list was unavailable; configured IDs were used only for capability enrichment.",
			})
		}
	}
	if len(body) > 0 {
		_, directMetadata, parseErr := extractUpstreamModelCatalog(body, account != nil && account.IsGrok())
		if parseErr == nil {
			catalog.Metadata = directMetadata
		}
	}

	// Enrich both the live list and concrete model_mapping targets. Dedicated
	// media models are intentionally excluded from Codex capability completeness.
	enrichIDs := dedupeAndSortModelIDs(append(append([]string{}, models...), configuredUpstreamModelsForCapabilitySync(account)...))
	capabilityIDs := capabilitySyncModelIDs(enrichIDs)
	if catalog.Metadata == nil {
		catalog.Metadata = make(map[string]UpstreamModelMetadata)
	}
	// A partial response must not erase a previously synced context limit.
	if previous := account.GetUpstreamModelMetadataSnapshot(); previous != nil {
		for _, modelID := range capabilityIDs {
			current := catalog.Metadata[modelID]
			prior, ok := previous.Models[modelID]
			if !ok {
				continue
			}
			if current.ContextWindow <= 0 {
				current.ContextWindow = prior.ContextWindow
			}
			if current.MaxContextWindow <= 0 && prior.MaxContextWindow >= current.ContextWindow {
				current.MaxContextWindow = prior.MaxContextWindow
			}
			catalog.Metadata[modelID] = current
		}
	}

	source := "upstream"
	if upstreamCatalogNeedsRegistry(capabilityIDs, catalog.Metadata) {
		registryMetadata, registryErr := s.fetchModelsDevMetadata(ctx, account, enrichIDs)
		if registryErr != nil {
			slog.Warn("upstream model capability metadata enrichment failed",
				"account_id", upstreamModelSyncAccountID(account),
				"platform", upstreamModelSyncPlatform(account),
				"error", registryErr,
			)
		} else {
			for modelID, fallback := range registryMetadata {
				current := catalog.Metadata[modelID]
				merged, changed := mergeUpstreamModelMetadata(current, fallback)
				catalog.Metadata[modelID] = merged
				if changed {
					source = "models.dev"
				}
			}
		}
	}

	completeMetadata := completeUpstreamModelMetadataSubset(capabilityIDs, catalog.Metadata)
	if !liveListAvailable {
		// A 404/405 from /models means discovery is unavailable, not that old
		// models were removed. Preserve the prior capability snapshot in that case.
		if previous := account.GetUpstreamModelMetadataSnapshot(); previous != nil {
			if completeMetadata == nil {
				completeMetadata = make(map[string]UpstreamModelMetadata)
			}
			for modelID, metadata := range previous.Models {
				if _, exists := completeMetadata[modelID]; !exists {
					completeMetadata[modelID] = metadata
				}
			}
		}
	}
	persistedCapabilities := false
	var capabilitySnapshot *UpstreamModelMetadataSnapshot
	if len(completeMetadata) > 0 && account != nil && strings.TrimSpace(account.ID) != "" && s.accountRepo != nil {
		capabilitySnapshot = &UpstreamModelMetadataSnapshot{
			Source:   source,
			SyncedAt: time.Now().UTC().Format(time.RFC3339),
			Models:   completeMetadata,
		}
		persistedCapabilities = true
	}
	if upstreamCatalogNeedsRegistry(capabilityIDs, catalog.Metadata) {
		warning := UpstreamModelSyncWarning{
			Code:    UpstreamModelMetadataIncompleteCode,
			Message: upstreamModelMetadataIncompleteMessage,
		}
		if persistedCapabilities {
			warning.Code = UpstreamModelMetadataPartialCode
			warning.Message = "Some model capabilities were saved; remaining models are still incomplete."
		}
		catalog.Warnings = append(catalog.Warnings, warning)
	}
	if err := s.saveUpstreamModelCatalog(ctx, account, catalog, !liveListAvailable, capabilitySnapshot); err != nil {
		return nil, err
	}
	if capabilitySnapshot != nil {
		account.SetUpstreamModelMetadataSnapshot(*capabilitySnapshot)
	}
	return catalog, nil
}

func (s *AccountTestService) fetchUpstreamModelList(ctx context.Context, account *Account) ([]string, []byte, error) {
	result, err := s.fetchUpstreamModelListWithObservation(ctx, account)
	if result == nil {
		return nil, nil, err
	}
	return result.Models, result.Body, err
}

type upstreamModelListFetchResult struct {
	Models          []string
	Body            []byte
	GrokObservation *GrokCatalogObservation
}

func (s *AccountTestService) fetchUpstreamModelListWithObservation(ctx context.Context, account *Account) (*upstreamModelListFetchResult, error) {
	started := time.Now().UTC()
	models, body, req, err := s.fetchUpstreamModelListRequest(ctx, account)
	result := &upstreamModelListFetchResult{Models: models, Body: body}
	if account != nil && account.IsGrok() {
		observation := buildGrokCatalogObservation(account, req, started, models, err)
		result.GrokObservation = &observation
	}
	return result, err
}

func (s *AccountTestService) fetchUpstreamModelListRequest(ctx context.Context, account *Account) ([]string, []byte, *http.Request, error) {
	if s == nil {
		return nil, nil, nil, newUpstreamModelSyncConfigError("Account test service is not configured", nil)
	}
	if account == nil {
		return nil, nil, nil, newUpstreamModelSyncConfigError("Account is required", nil)
	}
	if account.IsOpenAIOAuth() {
		if s.openAIGatewayService == nil {
			return nil, nil, nil, newUpstreamModelSyncConfigError("OpenAI OAuth model sync service is not configured", nil)
		}
		clientVersion := ""
		if s.settingService != nil {
			clientVersion = s.settingService.GetOpenAICodexClientVersion(ctx)
		}
		manifest, err := s.openAIGatewayService.FetchCodexModelsManifest(ctx, account, clientVersion, "")
		if err != nil {
			return nil, nil, nil, newUpstreamModelSyncUpstreamError("Failed to request OpenAI Codex model list", err)
		}
		if manifest == nil || len(manifest.Body) == 0 {
			return nil, nil, nil, newUpstreamModelSyncUpstreamError("OpenAI Codex returned no model list", nil)
		}
		models, err := extractUpstreamModelIDs(manifest.Body)
		if err != nil {
			return nil, nil, nil, newUpstreamModelSyncUpstreamError("OpenAI Codex model list response was not valid JSON", err)
		}
		if len(models) == 0 {
			return nil, nil, nil, newUpstreamModelSyncUpstreamError("OpenAI Codex returned no supported models", nil)
		}
		return models, manifest.Body, nil, nil
	}
	if s.httpUpstream == nil {
		return nil, nil, nil, newUpstreamModelSyncConfigError("Upstream HTTP client is not configured", nil)
	}

	req, err := s.buildUpstreamModelsRequest(ctx, account)
	if err != nil {
		return nil, nil, req, err
	}
	resp, err := s.doUpstreamModelsRequest(req, upstreamModelsProxyURL(account), account)
	if err != nil {
		return nil, nil, req, newUpstreamModelSyncUpstreamError("Failed to request upstream model list", err)
	}
	defer func() { _ = resp.Body.Close() }()

	bodyLimit := resolveModelsListReadLimit(s.cfg)
	body, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit+1))
	if err != nil {
		return nil, nil, req, newUpstreamModelSyncUpstreamError("Failed to read upstream model list", err)
	}
	if int64(len(body)) > bodyLimit {
		return nil, nil, req, newUpstreamModelSyncUpstreamError("Upstream model list response is too large", fmt.Errorf("response exceeds %d bytes", bodyLimit))
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, nil, req, &UpstreamModelSyncError{
			Kind:       UpstreamModelSyncErrorUpstream,
			Message:    fmt.Sprintf("Upstream model list request failed with HTTP %d", resp.StatusCode),
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("upstream model list returned HTTP %d", resp.StatusCode),
		}
	}

	extractModels := extractUpstreamModelIDs
	if account.IsGrok() {
		extractModels = extractGrokUpstreamModelIDs
	}
	models, err := extractModels(body)
	if err != nil {
		if errors.Is(err, errGrokCatalogEmpty) {
			return nil, nil, req, newUpstreamModelSyncUpstreamError("Upstream returned no supported models", err)
		}
		return nil, nil, req, newUpstreamModelSyncUpstreamError("Upstream model list response was not valid JSON", err)
	}
	if len(models) == 0 {
		return nil, nil, req, newUpstreamModelSyncUpstreamError("Upstream returned no supported models", nil)
	}
	return models, body, req, nil
}

func upstreamModelSyncStatusCode(err error) int {
	var syncErr *UpstreamModelSyncError
	if errors.As(err, &syncErr) {
		return syncErr.StatusCode
	}
	return 0
}

func upstreamModelListEndpointUnsupported(err error) bool {
	statusCode := upstreamModelSyncStatusCode(err)
	return statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed
}

func configuredUpstreamModelsForCapabilitySync(account *Account) []string {
	if account == nil {
		return nil
	}
	models := make([]string, 0)
	for _, mappedModel := range account.GetModelMapping() {
		mappedModel = strings.TrimSpace(mappedModel)
		if mappedModel == "" || strings.Contains(mappedModel, "*") {
			continue
		}
		models = append(models, mappedModel)
	}
	return dedupeAndSortModelIDs(models)
}

func capabilitySyncModelIDs(modelIDs []string) []string {
	filtered := make([]string, 0, len(modelIDs))
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		if modelID == "" || isCodexDedicatedMediaModel(modelID) {
			continue
		}
		filtered = append(filtered, modelID)
	}
	return dedupeAndSortModelIDs(filtered)
}

func upstreamModelSyncAccountID(account *Account) string {
	if account == nil {
		return ""
	}
	return account.ID
}

func upstreamModelSyncPlatform(account *Account) string {
	if account == nil {
		return ""
	}
	return account.Platform
}

func extractUpstreamModelCatalog(body []byte, grok bool) ([]string, map[string]UpstreamModelMetadata, error) {
	entries, err := extractUpstreamModelRawEntries(body)
	if err != nil {
		return nil, nil, err
	}
	selectID := upstreamModelEntryID
	if grok {
		selectID = grokUpstreamModelEntryID
	}
	models := make([]string, 0, len(entries))
	metadata := make(map[string]UpstreamModelMetadata)
	for _, raw := range entries {
		var capability upstreamModelCapabilityEntry
		if err := json.Unmarshal(raw, &capability); err != nil {
			continue
		}
		modelID := strings.TrimSpace(selectID(capability.upstreamModelEntry))
		if modelID == "" || CheckActiveModel(modelID) != nil {
			continue
		}
		models = append(models, modelID)
		entry := upstreamMetadataFromCapabilityEntry(modelID, capability)
		if upstreamModelMetadataIsUseful(entry) {
			metadata[modelID] = entry
		}
	}
	return dedupeAndSortModelIDs(models), metadata, nil
}

func extractUpstreamModelRawEntries(body []byte) ([]json.RawMessage, error) {
	var response struct {
		Data   []json.RawMessage `json:"data"`
		Models []json.RawMessage `json:"models"`
	}
	if err := json.Unmarshal(body, &response); err == nil && (response.Data != nil || response.Models != nil) {
		entries := make([]json.RawMessage, 0, len(response.Data)+len(response.Models))
		entries = append(entries, response.Data...)
		entries = append(entries, response.Models...)
		return entries, nil
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, fmt.Errorf("parse upstream model catalog: %w", err)
	}
	return entries, nil
}

func upstreamMetadataFromCapabilityEntry(modelID string, entry upstreamModelCapabilityEntry) UpstreamModelMetadata {
	levels := reasoningLevelsFromRawEntries(entry.SupportedReasoningLevels)
	if len(levels) == 0 {
		levels = reasoningLevelsFromModelsDevOptions(entry.ReasoningOptions)
	}
	reasoning := entry.Reasoning
	if reasoning == nil && len(levels) > 0 {
		inferred := len(levels) != 1 || levels[0] != "none"
		reasoning = &inferred
	}
	modalities := entry.InputModalities
	if len(modalities) == 0 {
		modalities = entry.Modalities.Input
	}
	contextWindow := entry.ContextWindow
	if contextWindow <= 0 {
		contextWindow = entry.MaxContextWindow
	}
	if contextWindow <= 0 {
		contextWindow = entry.Limit.Context
	}
	maxOutputTokens := entry.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = entry.Limit.Output
	}
	defaultLevel := normalizeReasoningLevel(entry.DefaultReasoningLevel)
	if defaultLevel == "" && len(levels) > 0 {
		defaultLevel = levels[0]
	}
	toolCapabilities := make(map[string]json.RawMessage)
	applyCodexToolCapabilities(toolCapabilities, entry.CodexToolCapabilities, true)
	applyCodexToolCapabilities(toolCapabilities, map[string]json.RawMessage{
		"supports_search_tool":  entry.SupportsSearchTool,
		"apply_patch_tool_type": entry.ApplyPatchToolType,
		"comp_hash":             entry.CompHash,
		"tool_mode":             entry.ToolMode,
		"use_responses_lite":    entry.UseResponsesLite,
	}, false)
	displayName := strings.TrimSpace(entry.DisplayName)
	if displayName == "" && strings.TrimSpace(entry.Name) != "" && strings.TrimSpace(entry.Name) != modelID {
		displayName = strings.TrimSpace(entry.Name)
	}
	return UpstreamModelMetadata{
		ID:                       modelID,
		DisplayName:              displayName,
		Description:              strings.TrimSpace(entry.Description),
		Reasoning:                reasoning,
		DefaultReasoningLevel:    defaultLevel,
		SupportedReasoningLevels: levels,
		InputModalities:          normalizeCodexInputModalities(modalities),
		ContextWindow:            contextWindow,
		MaxContextWindow:         entry.MaxContextWindow,
		MaxOutputTokens:          maxOutputTokens,
		CodexToolCapabilities:    toolCapabilities,
	}
}

func reasoningLevelsFromRawEntries(entries []json.RawMessage) []string {
	levels := make([]string, 0, len(entries))
	for _, raw := range entries {
		var effort string
		if err := json.Unmarshal(raw, &effort); err == nil {
			levels = append(levels, effort)
			continue
		}
		var level struct {
			Effort string `json:"effort"`
		}
		if err := json.Unmarshal(raw, &level); err == nil {
			levels = append(levels, level.Effort)
		}
	}
	return normalizeReasoningLevels(levels)
}

func normalizeReasoningLevels(levels []string) []string {
	seen := make(map[string]struct{}, len(levels))
	normalized := make([]string, 0, len(levels))
	for _, level := range levels {
		level = normalizeReasoningLevel(level)
		if level == "" {
			continue
		}
		if _, exists := seen[level]; exists {
			continue
		}
		seen[level] = struct{}{}
		normalized = append(normalized, level)
	}
	return normalized
}

func normalizeReasoningLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "off", "disabled":
		return "none"
	case "extra-high", "extra_high":
		return "xhigh"
	case "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra":
		return strings.ToLower(strings.TrimSpace(level))
	default:
		return ""
	}
}

func normalizeCodexInputModalities(modalities []string) []string {
	seen := make(map[string]struct{}, len(modalities))
	normalized := make([]string, 0, len(modalities))
	for _, modality := range modalities {
		modality = strings.ToLower(strings.TrimSpace(modality))
		if modality != "text" && modality != "image" && modality != "audio" {
			continue
		}
		if _, exists := seen[modality]; exists {
			continue
		}
		seen[modality] = struct{}{}
		normalized = append(normalized, modality)
	}
	return normalized
}

func upstreamCatalogNeedsRegistry(models []string, metadata map[string]UpstreamModelMetadata) bool {
	for _, modelID := range models {
		model, ok := metadata[strings.TrimSpace(modelID)]
		if !ok || !upstreamModelMetadataIsUseful(model) || model.Reasoning == nil || len(model.InputModalities) == 0 || model.ContextWindow <= 0 {
			return true
		}
		if *model.Reasoning && len(model.SupportedReasoningLevels) == 0 {
			return true
		}
	}
	return false
}

func upstreamModelMetadataIsUseful(metadata UpstreamModelMetadata) bool {
	return strings.TrimSpace(metadata.DisplayName) != "" ||
		strings.TrimSpace(metadata.Description) != "" ||
		metadata.Reasoning != nil ||
		len(metadata.SupportedReasoningLevels) > 0 ||
		len(metadata.InputModalities) > 0 ||
		metadata.ContextWindow > 0 ||
		metadata.MaxContextWindow > 0 ||
		metadata.MaxOutputTokens > 0
}

func upstreamModelMetadataIsComplete(metadata UpstreamModelMetadata) bool {
	if metadata.Reasoning == nil || len(normalizeCodexInputModalities(metadata.InputModalities)) == 0 || metadata.ContextWindow <= 0 {
		return false
	}
	return !*metadata.Reasoning || len(normalizeReasoningLevels(metadata.SupportedReasoningLevels)) > 0
}

func completeUpstreamModelMetadataSubset(modelIDs []string, metadata map[string]UpstreamModelMetadata) map[string]UpstreamModelMetadata {
	if len(metadata) == 0 {
		return nil
	}
	complete := make(map[string]UpstreamModelMetadata)
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		entry, ok := metadata[modelID]
		if modelID == "" || !ok || !upstreamModelMetadataIsComplete(entry) {
			continue
		}
		if strings.TrimSpace(entry.ID) == "" {
			entry.ID = modelID
		}
		complete[modelID] = entry
	}
	if len(complete) == 0 {
		return nil
	}
	return complete
}

func mergeUpstreamModelMetadata(primary, fallback UpstreamModelMetadata) (UpstreamModelMetadata, bool) {
	merged := primary
	changed := false
	if strings.TrimSpace(merged.ID) == "" && strings.TrimSpace(fallback.ID) != "" {
		merged.ID = strings.TrimSpace(fallback.ID)
		changed = true
	}
	if strings.TrimSpace(merged.DisplayName) == "" && strings.TrimSpace(fallback.DisplayName) != "" {
		merged.DisplayName = strings.TrimSpace(fallback.DisplayName)
		changed = true
	}
	if strings.TrimSpace(merged.Description) == "" && strings.TrimSpace(fallback.Description) != "" {
		merged.Description = strings.TrimSpace(fallback.Description)
		changed = true
	}
	if merged.Reasoning == nil && fallback.Reasoning != nil {
		reasoning := *fallback.Reasoning
		merged.Reasoning = &reasoning
		changed = true
	}
	if strings.TrimSpace(merged.DefaultReasoningLevel) == "" && strings.TrimSpace(fallback.DefaultReasoningLevel) != "" {
		merged.DefaultReasoningLevel = strings.TrimSpace(fallback.DefaultReasoningLevel)
		changed = true
	}
	if len(merged.SupportedReasoningLevels) == 0 && len(fallback.SupportedReasoningLevels) > 0 {
		merged.SupportedReasoningLevels = append([]string(nil), fallback.SupportedReasoningLevels...)
		changed = true
	}
	if len(merged.InputModalities) == 0 && len(fallback.InputModalities) > 0 {
		merged.InputModalities = append([]string(nil), fallback.InputModalities...)
		changed = true
	}
	if merged.ContextWindow <= 0 && fallback.ContextWindow > 0 {
		merged.ContextWindow = fallback.ContextWindow
		if merged.MaxContextWindow <= 0 {
			merged.MaxContextWindow = fallback.MaxContextWindow
		}
		changed = true
	}
	if merged.MaxOutputTokens <= 0 && fallback.MaxOutputTokens > 0 {
		merged.MaxOutputTokens = fallback.MaxOutputTokens
		changed = true
	}
	if merged.CodexToolCapabilities == nil {
		merged.CodexToolCapabilities = make(map[string]json.RawMessage)
	}
	if applyCodexToolCapabilities(merged.CodexToolCapabilities, fallback.CodexToolCapabilities, false) {
		changed = true
	}
	return merged, changed
}

func (s *AccountTestService) fetchModelsDevMetadata(ctx context.Context, account *Account, modelIDs []string) (map[string]UpstreamModelMetadata, error) {
	if s == nil || s.httpUpstream == nil || account == nil {
		return nil, fmt.Errorf("model metadata registry is not configured")
	}
	registry, err := s.fetchModelsDevRegistry(ctx, account)
	if err != nil {
		return nil, err
	}
	provider, ok := matchModelsDevProvider(registry, s.upstreamModelRegistryBaseURL(ctx, account))
	if !ok {
		return nil, fmt.Errorf("no model metadata provider matches account base URL")
	}

	metadata := make(map[string]UpstreamModelMetadata)
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		model, found := provider.Models[modelID]
		if !found {
			for candidateID, candidate := range provider.Models {
				if strings.EqualFold(strings.TrimSpace(candidateID), modelID) || strings.EqualFold(strings.TrimSpace(candidate.ID), modelID) {
					model = candidate
					found = true
					break
				}
			}
		}
		if !found {
			continue
		}
		entry := upstreamMetadataFromModelsDevModel(modelID, model)
		if upstreamModelMetadataIsUseful(entry) {
			metadata[modelID] = entry
		}
	}
	return metadata, nil
}

func (s *AccountTestService) fetchModelsDevRegistry(ctx context.Context, account *Account) (map[string]modelsDevProvider, error) {
	now := time.Now()
	s.modelMetadataRegistryMu.Lock()
	if len(s.modelMetadataRegistry) > 0 && now.Sub(s.modelMetadataRegistryAt) < modelsDevRegistryTTL {
		cached := s.modelMetadataRegistry
		s.modelMetadataRegistryMu.Unlock()
		return cached, nil
	}
	s.modelMetadataRegistryMu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsDevRegistryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.doUpstreamModelsRequest(req, upstreamModelsProxyURL(account), account)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("model metadata registry returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamModelsBodyLimit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > upstreamModelsBodyLimit {
		return nil, fmt.Errorf("model metadata registry response exceeds %d bytes", upstreamModelsBodyLimit)
	}
	var registry map[string]modelsDevProvider
	if err := json.Unmarshal(body, &registry); err != nil {
		return nil, fmt.Errorf("parse model metadata registry: %w", err)
	}
	if len(registry) == 0 {
		return nil, fmt.Errorf("model metadata registry is empty")
	}

	s.modelMetadataRegistryMu.Lock()
	s.modelMetadataRegistry = registry
	s.modelMetadataRegistryAt = now
	s.modelMetadataRegistryMu.Unlock()
	return registry, nil
}

func upstreamMetadataFromModelsDevModel(modelID string, model modelsDevModel) UpstreamModelMetadata {
	levels := reasoningLevelsFromModelsDevOptions(model.ReasoningOptions)
	reasoning := model.Reasoning
	if reasoning == nil && len(levels) > 0 {
		inferred := true
		reasoning = &inferred
	}
	metadata := UpstreamModelMetadata{
		ID:                       strings.TrimSpace(modelID),
		DisplayName:              strings.TrimSpace(model.Name),
		Description:              strings.TrimSpace(model.Description),
		Reasoning:                reasoning,
		SupportedReasoningLevels: levels,
		InputModalities:          normalizeCodexInputModalities(model.Modalities.Input),
		ContextWindow:            model.Limit.Context,
		MaxContextWindow:         model.Limit.Context,
		MaxOutputTokens:          model.Limit.Output,
	}
	if len(levels) > 0 {
		metadata.DefaultReasoningLevel = levels[0]
	}
	if strings.TrimSpace(model.ID) != "" {
		metadata.ID = strings.TrimSpace(model.ID)
	}
	return metadata
}

func reasoningLevelsFromModelsDevOptions(options []modelsDevReasoningOption) []string {
	levels := make([]string, 0)
	for _, option := range options {
		if !strings.EqualFold(strings.TrimSpace(option.Type), "effort") {
			continue
		}
		for _, value := range option.Values {
			if value == nil {
				levels = append(levels, "none")
				continue
			}
			if effort, ok := value.(string); ok {
				levels = append(levels, effort)
			}
		}
	}
	return normalizeReasoningLevels(levels)
}

func (s *AccountTestService) upstreamModelRegistryBaseURL(ctx context.Context, account *Account) string {
	if account == nil {
		return ""
	}
	switch {
	case account.IsOpenAI() || account.IsCNProvider():
		return account.GetOpenAIFormatBaseURL()
	case account.IsGrok():
		if s != nil && s.settingService != nil {
			return s.settingService.ResolveGrokBaseURL(ctx, account)
		}
		return account.GetGrokBaseURL()
	case account.IsGemini():
		return account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
	case account.IsAnthropic():
		if baseURL := strings.TrimSpace(account.GetBaseURL()); baseURL != "" {
			return baseURL
		}
		return "https://api.anthropic.com"
	case account.Platform == PlatformAntigravity:
		return account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
	default:
		return strings.TrimSpace(account.GetCredential("base_url"))
	}
}

func matchModelsDevProvider(registry map[string]modelsDevProvider, accountBaseURL string) (modelsDevProvider, bool) {
	if provider, ok := matchModelsDevProviderByAPIURL(registry, accountBaseURL); ok {
		return provider, true
	}
	return matchModelsDevProviderByKnownHost(registry, accountBaseURL)
}

func matchModelsDevProviderByAPIURL(registry map[string]modelsDevProvider, accountBaseURL string) (modelsDevProvider, bool) {
	accountBaseURL = normalizeModelRegistryBaseURL(accountBaseURL)
	if accountBaseURL == "" {
		return modelsDevProvider{}, false
	}
	var best modelsDevProvider
	bestScore := -1
	for _, provider := range registry {
		providerBaseURL := normalizeModelRegistryBaseURL(provider.API)
		if providerBaseURL == "" {
			continue
		}
		if accountBaseURL != providerBaseURL &&
			!strings.HasPrefix(accountBaseURL, providerBaseURL+"/") &&
			!strings.HasPrefix(providerBaseURL, accountBaseURL+"/") {
			continue
		}
		if len(providerBaseURL) > bestScore {
			best = provider
			bestScore = len(providerBaseURL)
		}
	}
	return best, bestScore >= 0
}

func matchModelsDevProviderByKnownHost(registry map[string]modelsDevProvider, accountBaseURL string) (modelsDevProvider, bool) {
	normalized := normalizeModelRegistryBaseURL(accountBaseURL)
	parsed, err := url.Parse(normalized)
	if err != nil || parsed.Hostname() == "" {
		return modelsDevProvider{}, false
	}
	var providerID string
	switch strings.ToLower(strings.TrimSpace(parsed.Hostname())) {
	case "api.openai.com", "chatgpt.com":
		providerID = "openai"
	default:
		return modelsDevProvider{}, false
	}
	provider, ok := registry[providerID]
	if !ok || len(provider.Models) == 0 {
		return modelsDevProvider{}, false
	}
	if strings.TrimSpace(provider.ID) == "" {
		provider.ID = providerID
	}
	return provider, true
}

func normalizeModelRegistryBaseURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	path := strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(strings.ToLower(path), "/models") {
		path = strings.TrimRight(path[:len(path)-len("/models")], "/")
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host) + path
}

func (s *AccountTestService) saveGrokCatalogObservation(ctx context.Context, account *Account, observation *GrokCatalogObservation) error {
	if s == nil || account == nil || !account.IsGrok() || account.ID == "" || observation == nil {
		return nil
	}
	snap, err := PersistGrokCatalogObservation(ctx, s.accountRepo, account.ID, *observation)
	if err != nil {
		return err
	}
	rememberGrokObservedSnapshot(account, snap)
	return nil
}

func (s *AccountTestService) keepGrokCatalogFailure(ctx context.Context, account *Account, observation *GrokCatalogObservation) {
	if err := s.saveGrokCatalogObservation(ctx, account, observation); err != nil {
		slog.Warn("grok model catalog observation was not saved",
			"account_id", upstreamModelSyncAccountID(account),
			"platform", upstreamModelSyncPlatform(account),
			"error", err,
		)
	}
}
