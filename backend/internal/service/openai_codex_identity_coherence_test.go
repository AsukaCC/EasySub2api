//go:build unit

package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AsukaCC/EasySub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestScopeCodexAccountIdentityValue_PreservesWindowSuffixAndMatchesThread(t *testing.T) {
	account := protectionTestAccount("chatgpt-window-coherence")
	const rawThread = "019d0000-1111-7222-8333-444444444444"

	scopedThread := scopeCodexAccountIdentityValue(account, "", "thread", rawThread)
	scopedWindow0 := scopeCodexAccountIdentityValue(account, "", "window", rawThread+":0")
	scopedWindow2 := scopeCodexAccountIdentityValue(account, "", "window", rawThread+":2")
	scopedBare := scopeCodexAccountIdentityValue(account, "", "window", "bare-window-id")

	require.Regexp(t, uuidV4Pattern, scopedThread)
	require.Equal(t, scopedThread+":0", scopedWindow0)
	require.Equal(t, scopedThread+":2", scopedWindow2)
	require.Regexp(t, uuidV4Pattern, scopedBare)
}

func TestBuildUpstreamRequest_CodexHTTPHeaderBodyIdentityCoherence(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		rawSession = "11111111-2222-4333-8444-555555555555"
		rawThread  = "66666666-7777-4888-8999-aaaaaaaaaaaa"
		rawReqID   = "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff"
		rawTurnID  = "12121212-3434-4565-8787-909090909090"
		rawInstall = "abababab-cdcd-4efe-8121-343434343434"
	)

	turnMetadata := `{"installation_id":"` + rawInstall + `","session_id":"` + rawSession + `","thread_id":"` + rawThread + `","turn_id":"` + rawTurnID + `","window_id":"` + rawThread + `:0","window_number":0,"sandbox":"danger-full-access"}`
	body := []byte(`{"model":"gpt-6.2-sol","instructions":"test","input":[],"stream":true,"prompt_cache_key":"` + rawSession + `"}`)

	newContext := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
		c.Request.Header.Set("originator", "codex_chatgpt_desktop")
		c.Request.Header.Set("User-Agent", "codex_chatgpt_desktop/26.1212.42035 (Mac OS 15; arm64)")
		c.Request.Header.Set("session_id", rawSession)
		c.Request.Header.Set("session-id", rawSession)
		c.Request.Header.Set("conversation_id", rawSession)
		c.Request.Header.Set("thread-id", rawThread)
		c.Request.Header.Set("x-client-request-id", rawReqID)
		c.Request.Header.Set("x-codex-installation-id", rawInstall)
		c.Request.Header.Set("x-codex-window-id", rawThread+":0")
		c.Request.Header.Set("x-codex-turn-metadata", turnMetadata)
		c.Request.Header.Set("x-openai-actor-authorization", "local-image-extension")
		return c
	}

	assertCoherent := func(t *testing.T, account *Account, req *http.Request) {
		t.Helper()
		wantSession := scopeCodexAccountIdentityValue(account, "", "session", rawSession)
		wantThread := scopeCodexAccountIdentityValue(account, "", "thread", rawThread)
		wantWindow := wantThread + ":0"
		wantReqID := scopeCodexAccountIdentityValue(account, "", "request", rawReqID)
		wantInstall := scopeCodexAccountIdentityValue(account, "", "installation", rawInstall)

		require.Empty(t, req.Header.Get("x-openai-actor-authorization"), "non-whitelisted local actor header must never reach upstream")
		require.Equal(t, wantSession, req.Header.Get("session_id"))
		require.Equal(t, wantSession, req.Header.Get("session-id"))
		require.Equal(t, wantSession, req.Header.Get("conversation_id"))
		require.Equal(t, wantThread, req.Header.Get("thread-id"))
		require.Equal(t, wantReqID, req.Header.Get("x-client-request-id"))
		require.Equal(t, wantInstall, req.Header.Get("x-codex-installation-id"))
		require.Equal(t, wantWindow, req.Header.Get("x-codex-window-id"))

		meta := req.Header.Get("x-codex-turn-metadata")
		require.Equal(t, wantSession, gjson.Get(meta, "session_id").String())
		require.Equal(t, wantThread, gjson.Get(meta, "thread_id").String())
		require.Equal(t, wantWindow, gjson.Get(meta, "window_id").String())
		require.Equal(t, int64(0), gjson.Get(meta, "window_number").Int())

		outBody, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.Equal(t, wantSession, gjson.GetBytes(outBody, "prompt_cache_key").String(), "body prompt_cache_key must match header session_id")
	}

	t.Run("non-passthrough", func(t *testing.T) {
		account := protectionTestAccount("chatgpt-http-coherent")
		svc := &OpenAIGatewayService{}
		req, err := svc.buildUpstreamRequest(context.Background(), newContext(), account, body, "oauth-token", true, rawSession, true)
		require.NoError(t, err)
		assertCoherent(t, account, req)
	})

	t.Run("passthrough", func(t *testing.T) {
		account := protectionTestAccount("chatgpt-http-passthrough-coherent")
		account.Extra["openai_oauth_passthrough"] = true
		svc := &OpenAIGatewayService{}
		req, err := svc.buildUpstreamRequestOpenAIPassthrough(context.Background(), newContext(), account, body, "oauth-token")
		require.NoError(t, err)
		assertCoherent(t, account, req)
	})
}

func TestApplySimulatedCodexExecHeaders_PreservesTurnMetadataThreadAndWindow(t *testing.T) {
	const (
		sessionID = "11111111-2222-4333-8444-555555555555"
		threadID  = "66666666-7777-4888-8999-aaaaaaaaaaaa"
	)
	h := make(http.Header)
	h.Set("originator", "codex_exec")
	h.Set("session_id", sessionID)
	h.Set("x-codex-turn-metadata", `{"session_id":"`+sessionID+`","thread_id":"`+threadID+`","window_id":"`+threadID+`:0","window_number":0}`)

	applySimulatedCodexExecHeaders(h, []byte(`{"model":"gpt-6.2-sol"}`), false)

	require.Equal(t, sessionID, h.Get("session-id"))
	require.Equal(t, threadID, h.Get("thread-id"))
	require.Equal(t, threadID, h.Get("x-client-request-id"))
	require.Equal(t, threadID+":0", h.Get("x-codex-window-id"))
}

func TestPrepareCodexHTTPIdentityBody_SkipsDoubleConvergence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	account := newTestOAuthAccount("9901", map[string]any{
		codexFingerprintModeExtraKey: "session",
	})
	account.Credentials = map[string]any{"chatgpt_account_id": "chatgpt-double-check"}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	c.Request.Header.Set("session-id", "client-sess-1")

	ids := resolveCodexFingerprintIDsFromRequest(account, c.Request.Header)
	require.NotNil(t, ids)
	stageCodexFingerprintIDs(c, ids)

	body := []byte(`{"model":"gpt-6.2-sol","client_metadata":{"session_id":"client-sess-1"}}`)
	once, modified, err := applyCodexFingerprintClientMetadataRaw(body, ids)
	require.NoError(t, err)
	require.True(t, modified)
	require.True(t, ids.bodyApplied)

	// Calling prepareCodexHTTPIdentityBody afterwards must be a fast no-op returning the same bytes.
	twice, err := prepareCodexHTTPIdentityBody(c, account, once)
	require.NoError(t, err)
	require.Equal(t, string(once), string(twice))
}

func TestLogOpenAISafetyReviewDetailsIfPresent_LogsBeforeStripping(t *testing.T) {
	core, recorded := observer.New(zap.WarnLevel)
	ctx := logger.IntoContext(context.Background(), zap.New(core))

	account := &Account{ID: "acc-safety-1", Name: "oauth-pool-01"}
	payload := []byte(`{"type":"response.failed","response":{"status":"failed","error":{"code":"misalignment_policy_violation","message":"This request was blocked by our safety systems. Reason: Potentially unintended activity.","misalignment":{"errorType":"POTENTIALLY_UNINTENDED_ACTIVITY","detailedExplanation":"test explanation"}}}}`)

	logOpenAISafetyReviewDetailsIfPresent(ctx, account, "http_passthrough_stream", "a77b5a6c-288f-4a0c-ac75-d8c829e099c7", "response.failed", payload)
	stripped, ok := stripOpenAISafetyReviewDetailsForClient(payload)
	require.True(t, ok)
	require.False(t, gjson.GetBytes(stripped, "response.error.misalignment").Exists(), "client payload must still have misalignment stripped")

	entries := recorded.FilterMessage("openai.upstream_safety_review_stripped").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, "acc-safety-1", fields["account_id"])
	require.Equal(t, "oauth-pool-01", fields["account_name"])
	require.Equal(t, "a77b5a6c-288f-4a0c-ac75-d8c829e099c7", fields["upstream_request_id"])
	require.Equal(t, "misalignment_policy_violation", fields["error_code"])
	require.Contains(t, fields["misalignment"], "POTENTIALLY_UNINTENDED_ACTIVITY")
}
