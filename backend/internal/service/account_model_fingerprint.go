package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/pkg/claude"
	apperrors "github.com/AsukaCC/EasySub2api/internal/pkg/errors"
	"github.com/AsukaCC/EasySub2api/internal/pkg/modeltrace"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ModelFingerprintExtraKey = "model_fingerprint"
const ModelFingerprintRetention = 7 * 24 * time.Hour
const modelFingerprintQueueTTL = 24 * time.Hour
const modelFingerprintMaxTokens = 1536
const modelFingerprintProbeTimeout = 90 * time.Second

// Sampling can run concurrently. Serialize CPU-heavy scoring so jobs reuse
// the embedded runtime and don't consume each other's scoring timeouts.
var fingerprintScoringSlot = make(chan struct{}, 1)

type ModelFingerprintSnapshot struct {
	APIKeyID         string             `json:"api_key_id,omitempty"`
	GroupID          *string            `json:"group_id,omitempty"`
	ResolvedProtocol string             `json:"resolved_protocol,omitempty"`
	UserID           string             `json:"user_id,omitempty"`
	Protocol         string             `json:"protocol,omitempty"`
	ReasoningEffort  string             `json:"reasoning_effort,omitempty"`
	Source           string             `json:"source,omitempty"`
	ID               string             `json:"id"`
	Model            string             `json:"model"`
	Status           string             `json:"status"`
	SamplingMode     string             `json:"sampling_mode"`
	Completed        int                `json:"completed"`
	Valid            int                `json:"valid"`
	Total            int                `json:"total"`
	StartedAt        time.Time          `json:"started_at"`
	ExpiresAt        time.Time          `json:"expires_at"`
	FinishedAt       *time.Time         `json:"finished_at,omitempty"`
	Error            string             `json:"error,omitempty"`
	QueueReason      string             `json:"queue_reason,omitempty"`
	Result           *modeltrace.Result `json:"result,omitempty"`
}

// Separate capability keeps the general account repository contract unchanged.
type modelFingerprintStore interface {
	ClaimModelFingerprint(context.Context, string, *ModelFingerprintSnapshot) (bool, error)
	SaveModelFingerprint(context.Context, string, *ModelFingerprintSnapshot) error
}

func (s *AccountTestService) GetModelFingerprint(ctx context.Context, id string) (*ModelFingerprintSnapshot, error) {
	a, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ParseModelFingerprintSnapshot(a.Extra[ModelFingerprintExtraKey], time.Now())
}

// The worker lease (expires_at) is separate from the completed result's lifetime.
func ParseModelFingerprintSnapshot(raw any, now time.Time) (*ModelFingerprintSnapshot, error) {
	if raw == nil {
		return nil, nil
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var snapshot ModelFingerprintSnapshot
	if err := json.Unmarshal(body, &snapshot); err != nil {
		return nil, err
	}
	finished := snapshot.StartedAt
	if !snapshot.ExpiresAt.IsZero() {
		finished = snapshot.ExpiresAt
	}
	if snapshot.FinishedAt != nil {
		finished = *snapshot.FinishedAt
	}
	retentionStart := finished
	if snapshot.SamplingMode == "independent" {
		retentionStart = snapshot.StartedAt
	}
	if !now.Before(retentionStart.Add(ModelFingerprintRetention)) {
		return nil, nil
	}
	if IsModelFingerprintPending(snapshot.Status) && !now.Before(snapshot.ExpiresAt) {
		snapshot.Status = "failed"
		snapshot.Error = "interrupted"
		snapshot.FinishedAt = &finished
	}
	return &snapshot, nil
}

// DirectModelTestAccount isolates test routing from the account's saved allowlist.
func DirectModelTestAccount(account *Account) *Account {
	copy := *account
	copy.Credentials = maps.Clone(account.Credentials)
	delete(copy.Credentials, "model_mapping")
	copy.modelMappingCacheReady = false
	copy.modelMappingCache = nil
	return &copy
}

func (s *AccountTestService) StartModelFingerprint(ctx context.Context, id, model, userID string, options ...ModelFingerprintOptions) (*ModelFingerprintSnapshot, error) {
	model = strings.TrimSpace(model)
	a, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if model == "" || len(model) > 100 || strings.ContainsAny(model, "\r\n*") {
		return nil, apperrors.BadRequest("INVALID_MODEL", "Select a text model")
	}
	if err := CheckActiveModel(model); err != nil {
		return nil, err
	}
	if !IsModelFingerprintTextModel(model) {
		return nil, apperrors.BadRequest("INVALID_MODEL", "Model fingerprinting requires an available text model")
	}
	skipReason := s.fingerprintSkipReason(ctx, a)
	if skipReason == "" {
		if err := ValidateAccountProtectionConfiguration(a); err != nil {
			return nil, err
		}
	}
	var option ModelFingerprintOptions
	var preparationErr error
	var selectedKey *APIKey
	if len(options) > 0 {
		option = options[0]
		option.Model = model
		selectedKey, err = s.fingerprintKey(ctx, a, userID, option.APIKeyID)
		if err == nil && skipReason == "" {
			err = s.validateFingerprintOptions(ctx, a, &option)
		}
		if err != nil {
			if option.Source != "scheduled" {
				return nil, err
			}
			preparationErr = err
		}
	}
	if userID == "" || s.modelFingerprintUsage == nil {
		return nil, errors.New("model fingerprint usage logging unavailable")
	}
	store, ok := s.accountRepo.(modelFingerprintQueueStore)
	if !ok {
		return nil, errors.New("model fingerprint store unavailable")
	}
	now := time.Now().UTC()
	snapshot := &ModelFingerprintSnapshot{ID: uuid.NewString(), Model: model, Status: "queued", SamplingMode: "single_conversation", Total: modeltrace.QueryCount, StartedAt: now, ExpiresAt: now.Add(modelFingerprintQueueTTL), QueueReason: "workers_busy"}
	if skipReason == "account_busy" {
		snapshot.QueueReason = skipReason
		skipReason = ""
	}
	snapshot.UserID = userID
	if selectedKey != nil {
		snapshot.APIKeyID, snapshot.GroupID = selectedKey.ID, selectedKey.GroupID
	}
	if option.Protocol == "" && len(options) > 0 {
		option.Protocol = "auto"
	}
	if option.Protocol != "" {
		snapshot.Protocol, snapshot.ReasoningEffort, snapshot.Source = option.Protocol, option.ReasoningEffort, option.Source
		snapshot.SamplingMode = "independent"
	}
	claimed, err := store.ClaimModelFingerprint(ctx, id, snapshot)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, apperrors.New(409, "MODEL_FINGERPRINT_RUNNING", "An account fingerprint test is already queued or running")
	}
	if skipReason != "" || preparationErr != nil {
		snapshot.Status, snapshot.Error, snapshot.FinishedAt = "failed", "preparation_failed", &now
		snapshot.QueueReason = ""
		if skipReason != "" {
			snapshot.Status, snapshot.Error = "skipped", skipReason
		}
		if err := store.SaveModelFingerprint(ctx, id, snapshot); err != nil {
			return nil, err
		}
		return snapshot, nil
	}
	initial := *snapshot
	s.wakeModelFingerprintQueue()
	return &initial, nil
}

func IsModelFingerprintTextModel(model string) bool {
	m := strings.ToLower(model)
	for _, excluded := range []string{"image", "imagine", "video", "audio", "voice", "tts", "stt", "whisper", "realtime", "embedding", "rerank", "moderation", "dall-e", "sora", "veo", "imagen"} {
		if strings.Contains(m, excluded) {
			return false
		}
	}
	return strings.TrimSpace(model) != ""
}

func (s *AccountTestService) runModelFingerprint(id, userID string, snapshot *ModelFingerprintSnapshot, store modelFingerprintStore) {
	s.runModelFingerprintContext(context.Background(), id, userID, snapshot, store, nil)
}

func (s *AccountTestService) runModelFingerprintContext(parent context.Context, id, userID string, snapshot *ModelFingerprintSnapshot, store modelFingerprintStore, slot *modelFingerprintSlot) {
	ctx, cancel := context.WithTimeout(parent, time.Until(snapshot.ExpiresAt.Add(-15*time.Second)))
	defer cancel()
	defer func() {
		if recover() != nil {
			snapshot.Status = "failed"
			snapshot.Error = "internal_error"
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) && snapshot.Status != "completed" {
			snapshot.Status, snapshot.Error = "failed", "timeout"
		} else if errors.Is(ctx.Err(), context.Canceled) {
			snapshot.Status, snapshot.Error = "cancelled", ""
		}
		snapshot.QueueReason = ""
		finished := time.Now().UTC()
		snapshot.FinishedAt = &finished
		persistCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := store.SaveModelFingerprint(persistCtx, id, snapshot); err != nil {
			slog.Warn("model fingerprint result could not be saved", "account_id", id, "job_id", snapshot.ID)
		}
	}()
	if slot != nil && snapshot.Protocol != "" {
		a, err := s.accountRepo.GetByID(ctx, id)
		if err == nil {
			_, err = s.fingerprintKey(ctx, a, userID, snapshot.APIKeyID)
		}
		if err == nil {
			err = ValidateAccountProtectionConfiguration(a)
		}
		option := ModelFingerprintOptions{APIKeyID: snapshot.APIKeyID, Model: snapshot.Model, Protocol: snapshot.Protocol, ReasoningEffort: snapshot.ReasoningEffort}
		if err == nil {
			err = s.validateFingerprintOptions(ctx, a, &option)
		}
		if err != nil {
			snapshot.Status, snapshot.Error = "failed", "preparation_failed"
			return
		}
		snapshot.Protocol = option.Protocol
	}
	outputs := make([][]int, 0, modeltrace.QueryCount)
	conversation := &modelFingerprintConversation{id: snapshot.ID}
	challenges := modeltrace.Challenges()
	if snapshot.SamplingMode == "independent" {
		challenges = append(challenges, modeltrace.Challenges()...)
	}
	protocol := snapshot.Protocol
	native := protocol == fingerprintProtocolNative
	if protocol == "auto" {
		protocol = "chat"
	}
	for turn := 0; turn < len(challenges); {
		challenge := challenges[turn]
		if ctx.Err() != nil {
			snapshot.Status, snapshot.Error = "failed", "timeout"
			return
		}
		if slot != nil && !s.waitForFingerprintSlot(ctx, id, snapshot, store, slot) {
			return
		}
		if snapshot.SamplingMode == "independent" {
			conversation = &modelFingerprintConversation{id: uuid.NewString()}
		}
		probeCtx, stop := context.WithTimeout(ctx, modelFingerprintProbeTimeout)
		probe := &modelFingerprintProbe{model: snapshot.Model, prompt: challenge.Prompt, expected: challenge.Expected, cancel: stop, conversation: conversation, startedAt: time.Now()}
		probe.protocol, probe.effort, probe.native = protocol, snapshot.ReasoningEffort, native
		if native {
			// An empty probe protocol routes TestAccountConnection to the account's
			// own transport instead of the JSON API probe.
			probe.protocol = ""
		}
		probe.apiKeyID, probe.userID = snapshot.APIKeyID, userID
		probeCtx = context.WithValue(probeCtx, modelFingerprintContextKey{}, probe)
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/model-fingerprint", nil).WithContext(probeCtx)
		err := s.TestAccountConnection(c, id, snapshot.Model, challenge.Prompt, AccountTestModeDefault)
		var timeoutErr net.Error
		timedOut := !probe.enough && (errors.Is(probeCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeoutErr) && timeoutErr.Timeout()))
		stop()
		if probe.skipReason != "" {
			if probe.skipReason == "account_busy" && slot != nil {
				if !s.pauseFingerprint(ctx, id, snapshot, store, slot, "account_busy") {
					return
				}
				continue
			}
			snapshot.Status, snapshot.Error = "skipped", probe.skipReason
			return
		}
		if probe.billingFailed {
			snapshot.Status, snapshot.Error = "failed", "billing_failed"
			return
		}
		snapshot.Completed++
		if err := s.recordModelFingerprintUsage(userID, id, snapshot, turn, probe); err != nil {
			snapshot.Status = "failed"
			snapshot.Error = "billing_failed"
			slog.Warn("model fingerprint usage could not be saved", "account_id", id, "job_id", snapshot.ID)
			return
		}
		// Unlike preflight skips, a response reporting exhaustion has already
		// consumed a request. Settle it before stopping retries and scoring.
		if probe.quotaExhausted {
			snapshot.Status, snapshot.Error = "skipped", "quota_exhausted"
			return
		}
		turn++
		if !probe.enough && (err != nil || probe.failed || timedOut || !probe.complete) {
			snapshot.Status = "failed"
			snapshot.Error = "upstream_failed"
			if timedOut {
				snapshot.Error = "timeout"
			}
			if timedOut || snapshot.SamplingMode != "independent" || ctx.Err() != nil || probe.fatal {
				return
			}
			if snapshot.Protocol == "auto" && snapshot.Valid == 0 && probe.formatRejected {
				if protocol == "chat" {
					protocol = "anthropic"
				} else {
					protocol = "chat"
				}
			}
			snapshot.Status, snapshot.Error = "running", ""
			continue
		}
		numbers := modeltrace.ParseNumbers(probe.text.String())
		conversation.turns = append(conversation.turns, modelFingerprintTurn{role: "user", text: challenge.Prompt}, modelFingerprintTurn{role: "assistant", text: probe.text.String()})
		if len(numbers) >= modeltrace.MinimumNumbers(challenge.Expected) {
			outputs = append(outputs, numbers)
			snapshot.Valid++
			snapshot.ResolvedProtocol = protocol
		}
		if err := store.SaveModelFingerprint(ctx, id, snapshot); err != nil {
			snapshot.Status = "failed"
			snapshot.Error = "save_failed"
			return
		}
		if len(outputs) == modeltrace.QueryCount {
			break
		}
	}
	if len(outputs) == modeltrace.QueryCount {
		select {
		case fingerprintScoringSlot <- struct{}{}:
			defer func() { <-fingerprintScoringSlot }()
		case <-ctx.Done():
			return
		}
	}
	if s.fingerprintQuotaReached(ctx, id) {
		snapshot.Status, snapshot.Error = "skipped", "quota_exhausted"
		return
	}
	if len(outputs) != modeltrace.QueryCount {
		snapshot.Status = "failed"
		snapshot.Error = "insufficient_samples"
		return
	}
	result, err := modeltrace.Analyze(ctx, outputs)
	if err != nil {
		if s.fingerprintQuotaReached(ctx, id) {
			snapshot.Status, snapshot.Error = "skipped", "quota_exhausted"
			return
		}
		slog.Warn("model fingerprint analysis failed", "account_id", id, "job_id", snapshot.ID, "error", err)
		snapshot.Status = "failed"
		snapshot.Error = "analysis_failed"
		if errors.Is(err, context.DeadlineExceeded) {
			snapshot.Error = "analysis_timeout"
		}
		return
	}
	snapshot.Result = result
	snapshot.Status = "completed"
}

type modelFingerprintContextKey struct{}
type modelFingerprintTurn struct{ role, text string }
type modelFingerprintConversation struct {
	id           string
	claudeUserID string
	turns        []modelFingerprintTurn
}
type modelFingerprintProbe struct {
	quotaExhausted bool
	skipReason     string
	apiKeyID       string
	userID         string
	protocol       string
	effort         string
	native         bool
	fatal          bool
	formatRejected bool
	conversation   *modelFingerprintConversation
	model          string
	prompt         string
	expected       int
	text           strings.Builder
	cancel         context.CancelFunc
	enough         bool
	complete       bool
	failed         bool
	startedAt      time.Time
	firstTokenMs   *int
	upstreamModel  string
	usage          UsageLog
	billing        *OpenAIRecordUsageInput
	billingFailed  bool
}

func fingerprintProbe(ctx context.Context) *modelFingerprintProbe {
	p, _ := ctx.Value(modelFingerprintContextKey{}).(*modelFingerprintProbe)
	return p
}

func (p *modelFingerprintProbe) event(event TestEvent) {
	switch event.Type {
	case "test_start":
		p.upstreamModel = event.Model
	case "content":
		if p.firstTokenMs == nil && event.Text != "" {
			ms := int(time.Since(p.startedAt).Milliseconds())
			p.firstTokenMs = &ms
		}
		if p.enough || p.failed {
			return
		}
		if p.text.Len()+len(event.Text) > 16<<10 {
			p.failed = true
			p.cancel()
			return
		}
		_, _ = p.text.WriteString(event.Text)
		text := p.text.String()
		// Wait for a delimiter so a digit split over SSE chunks is not counted early.
		if len(text) > 0 && (text[len(text)-1] < '0' || text[len(text)-1] > '9') && len(modeltrace.ParseNumbers(text)) >= p.expected {
			p.enough = true
		}
	case "test_complete":
		p.complete = event.Success
	case "error":
		p.failed = true
	}
}

type modelFingerprintUsageWriter interface {
	Prepare(context.Context, *Account, *APIKey) (*OpenAIRecordUsageInput, error)
	Record(context.Context, *UsageLog, *OpenAIRecordUsageInput) error
}

func (s *AccountTestService) recordModelFingerprintUsage(userID, accountID string, snapshot *ModelFingerprintSnapshot, turn int, probe *modelFingerprintProbe) error {
	if probe.billing == nil {
		return nil // Billing admission failed before sending the model request.
	}
	log := probe.usage
	log.UserID, log.AccountID = userID, accountID
	log.APIKeyID, log.GroupID = snapshot.APIKeyID, snapshot.GroupID
	log.RequestID = fmt.Sprintf("fingerprint:%s:%d", snapshot.ID, turn+1)
	log.Model, log.RequestedModel = snapshot.Model, snapshot.Model
	// Native transports stream SSE; the JSON API probe (chat/anthropic) is buffered.
	log.RequestType, log.Stream = RequestTypeTest, probe.protocol == ""
	log.SessionID = &snapshot.ID
	log.CreatedAt = probe.startedAt
	ms := int(time.Since(probe.startedAt).Milliseconds())
	log.DurationMs, log.FirstTokenMs = &ms, probe.firstTokenMs
	if probe.upstreamModel != "" {
		log.UpstreamModel = &probe.upstreamModel
	}
	endpoint := "/admin/accounts/:id/model-fingerprint"
	log.InboundEndpoint = &endpoint
	upstreamEndpoint := ""
	if probe.protocol == "chat" {
		upstreamEndpoint = "/v1/chat/completions"
		log.UpstreamEndpoint = &upstreamEndpoint
	}
	if probe.protocol == "anthropic" {
		upstreamEndpoint = "/v1/messages"
		log.UpstreamEndpoint = &upstreamEndpoint
	}
	// Settle reported usage even when the request was cancelled or timed out.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.modelFingerprintUsage.Record(ctx, &log, probe.billing)
}

// Native identity/authentication stays in the existing test transport.
// Ordinary tests only replace the prompt; fingerprints also set sampling options.
func applyModelFingerprintPayload(ctx context.Context, payload map[string]any, protocol string, codex bool) {
	p := fingerprintProbe(ctx)
	if p == nil {
		applyAccountTestPrompt(ctx, payload, protocol)
		return
	}
	turns := append(append([]modelFingerprintTurn(nil), p.conversation.turns...), modelFingerprintTurn{role: "user", text: p.prompt})
	switch protocol {
	case "anthropic", "chat":
		messages := make([]map[string]any, 0, len(turns))
		for _, turn := range turns {
			messages = append(messages, map[string]any{"role": turn.role, "content": turn.text})
		}
		payload["messages"] = messages
		if metadata, ok := payload["metadata"].(map[string]string); ok {
			if p.conversation.claudeUserID == "" {
				p.conversation.claudeUserID = metadata["user_id"]
			}
			metadata["user_id"] = p.conversation.claudeUserID
		}
		payload["max_tokens"] = modelFingerprintMaxTokens
		delete(payload, "temperature")
		if protocol == "chat" {
			payload["stream_options"] = map[string]any{"include_usage": true}
			model, _ := payload["model"].(string)
			if modelFingerprintReasoningModel(model) {
				delete(payload, "max_tokens")
				payload["max_completion_tokens"] = modelFingerprintMaxTokens
			}
		}
	case "responses":
		input := make([]map[string]any, 0, len(turns))
		for _, turn := range turns {
			kind := "input_text"
			if turn.role == "assistant" {
				kind = "output_text"
			}
			input = append(input, map[string]any{"role": turn.role, "content": []map[string]any{{"type": kind, "text": turn.text}}})
		}
		payload["input"] = input
		delete(payload, "tools")
		if !codex {
			payload["max_output_tokens"] = modelFingerprintMaxTokens
		}
	case "gemini":
		contents := make([]map[string]any, 0, len(turns))
		for _, turn := range turns {
			role := turn.role
			if role == "assistant" {
				role = "model"
			}
			contents = append(contents, map[string]any{"role": role, "parts": []map[string]any{{"text": turn.text}}})
		}
		payload["contents"] = contents
		payload["generationConfig"] = map[string]any{"maxOutputTokens": modelFingerprintMaxTokens}
	}
	applyModelFingerprintEffort(p, payload, protocol)
}

func applyModelFingerprintEffort(probe *modelFingerprintProbe, payload map[string]any, protocol string) {
	model, _ := payload["model"].(string)
	if model == "" {
		// Gemini and Bedrock carry the model in the URL instead of the payload.
		model = probe.model
	}
	model = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(model), "models/"))
	// Legacy single-conversation jobs pin low effort; option-driven jobs (API probe
	// or native transport) send the administrator's choice and otherwise leave the
	// upstream default untouched.
	effort := "low"
	if probe.protocol != "" || probe.native {
		effort = probe.effort
		if effort == "" {
			return
		}
	}
	switch protocol {
	case "chat":
		if !modelFingerprintReasoningModel(model) && !grokSupportsReasoningEffort(model) && payload["reasoning_effort"] == nil {
			return
		}
		payload["reasoning_effort"] = effort
	case "responses":
		if !modelFingerprintReasoningModel(model) && !grokSupportsReasoningEffort(model) && payload["reasoning"] == nil {
			return
		}
		reasoning, _ := payload["reasoning"].(map[string]any)
		if reasoning == nil {
			reasoning = map[string]any{}
		}
		reasoning["effort"] = effort
		payload["reasoning"] = reasoning
	case "anthropic":
		if len(claude.EffortLevelsForModel(model)) == 0 {
			return
		}
		config, _ := payload["output_config"].(map[string]any)
		if config == nil {
			config = map[string]any{}
		}
		config["effort"] = effort
		payload["output_config"] = config
		delete(payload, "thinking")
	case "gemini":
		config, _ := payload["generationConfig"].(map[string]any)
		switch {
		case strings.HasPrefix(model, "gemini-3"):
			config["thinkingConfig"] = map[string]any{"thinkingLevel": effort, "includeThoughts": false}
		case strings.HasPrefix(model, "gemini-2.5"), strings.HasPrefix(model, "claude-"):
			// Budget-based APIs express the low tier with at most 1024 tokens.
			config["thinkingConfig"] = map[string]any{"thinkingBudget": geminiThinkingBudgetLowMax, "includeThoughts": false}
		default:
			return
		}
	default:
		return
	}
	probe.usage.ReasoningEffort = &effort
	probe.usage.RequestedReasoningEffort = &effort
}

func modelFingerprintReasoningModel(model string) bool {
	for _, prefix := range []string{"gpt-5", "gpt-6", "o1", "o3", "o4"} {
		if strings.HasPrefix(model, prefix) {
			return true
		}
	}
	return false
}

func applyModelFingerprintHeaders(req *http.Request) {
	if p := fingerprintProbe(req.Context()); p != nil {
		req.Header.Set("Session_ID", p.conversation.id)
		req.Header.Set("Conversation_ID", p.conversation.id)
	}
}

func modelFingerprintPayloadBytes(ctx context.Context, body []byte, protocol string) []byte {
	if fingerprintProbe(ctx) == nil && accountTestPrompt(ctx) == "" {
		return body
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) != nil {
		return body
	}
	applyModelFingerprintPayload(ctx, payload, protocol, false)
	result, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return result
}

func modelFingerprintSafeError(ctx context.Context, message string) string {
	if fingerprintProbe(ctx) != nil {
		return "Model fingerprint upstream request failed"
	}
	return message
}
