//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/pkg/openai"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGPT63SnapshotAndActiveEffort(t *testing.T) {
	const model = "gpt-6.3-astra-2026-12-11"
	require.Equal(t, model, normalizeCodexModel(model))
	require.Equal(t, model, NormalizeOpenAICompatRequestedModel(model))
	require.Equal(t, "gpt-6.3-astra", normalizeModelNameForPricing(model))
	require.False(t, openai.IsGPT63Astra("gpt-6.3-astra-healthcare"))
	require.Equal(t, "max", normalizeOpenAIReasoningEffortForModel("max", "gpt-future"))
	require.Equal(t, "xhigh", normalizeOpenAIReasoningEffortForModel("max", "gpt-5.4-2026-03-05"))
	body := []byte(`{"model":"public-alias","reasoning":{"experimental":{"persistent":{},"keep":true}},"input":[{"type":"configuration_update","reasoning":{"effort":"ultra"}},{"type":"configuration_update","reasoning":{"effort":"disabled"}},{"type":"configuration_update","reasoning":{"effort":"future"}}],"include":["message.output_text.logprobs","keep"],"temperature":0,"logprobs":true,"top_p":1,"top_logprobs":1}`)
	ctx := WithOpenAIReasoningEffortPolicyForModel(context.Background(), "high", nil, "downgrade", "public-alias")
	out, err := prepareAstraRequest(ctx, body, model, nil)
	require.NoError(t, err)
	for _, path := range []string{"temperature", "top_p", "top_logprobs", "logprobs", "reasoning.experimental.persistent"} {
		require.False(t, gjson.GetBytes(out, path).Exists(), path)
	}
	require.True(t, gjson.GetBytes(out, "reasoning.experimental.keep").Bool())
	require.Equal(t, "high", gjson.GetBytes(out, "reasoning.effort").String())
	require.Equal(t, "ultra", gjson.GetBytes(out, "input.0.reasoning.effort").String())
	require.Equal(t, "high", gjson.GetBytes(out, "input.1.reasoning.effort").String())
	require.Equal(t, "keep", gjson.GetBytes(out, "include.0").String())
	_, err = prepareAstraRequest(context.Background(), body, model, &OpenAIWSIngressHooks{MaxReasoningEffort: "max", MaxReasoningEffortOverLimit: "deny"})
	require.ErrorAs(t, err, new(*ReasoningEffortOverLimitError))
	_, err = prepareAstraRequest(ctx, []byte(`{"reasoning_effort":"none"}`), model, nil)
	require.Error(t, err)
}

func TestGPT63ForwardedCooldown(t *testing.T) {
	account := &Account{ID: "account", Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"model_mapping": map[string]any{"alias": "gpt-6.3-astra-high", "second": "gpt-6.3-astra-low"}}, Extra: map[string]any{modelRateLimitsKey: map[string]any{"gpt-6.3-astra": map[string]any{"rate_limit_reset_at": time.Now().Add(time.Hour).Format(time.RFC3339)}}}}
	gateway := &OpenAIGatewayService{}
	for range 3 {
		gateway.recordOpenAIAccountModelTransientFailure(account, "gpt-6.3-astra", time.Now())
	}
	for _, alias := range []string{"alias", "second"} {
		require.Positive(t, account.GetModelRateLimitRemainingTime(alias))
		require.True(t, gateway.isOpenAIAccountModelRuntimeBlocked(account, alias))
	}
	require.Zero(t, account.GetModelRateLimitRemainingTime("gpt-6.2-sol"))
}

func TestOpenAITierResolutionAndEndpointChange(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://relay.example/v1"}, Extra: map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true}}
	observer := &upstreamResponseModelObserver{}
	observer.ObserveOpenAI([]byte(`{"response":{"service_tier":"flex"}}`), "response.created")
	require.Empty(t, observer.ServiceTier())
	observer.ObserveOpenAI([]byte(`{"response":{"service_tier":"default"}}`), "response.completed")
	require.Equal(t, "default", observer.ServiceTier())
	require.Equal(t, "priority", ResolveOpenAIServiceTierBilling(account, "priority", observer.ServiceTier()).Billing)
	require.Equal(t, "flex", ResolveOpenAIServiceTierBilling(account, "priority", "flex").Billing)
	require.Equal(t, "default", ResolveOpenAIServiceTierBilling(account, "default", "priority").Billing)
	extra, err := prepareOpenAIAccountOptions(account, "https://other.example", account.Extra)
	require.NoError(t, err)
	require.NotContains(t, extra, OpenAIIgnoreDefaultServiceTierDowngradeExtraKey)
	account.Credentials["base_url"] = "https://api.openai.com/v1"
	require.Error(t, validateOpenAIAccountOptions(account, account.GetOpenAIBaseURL(), account.Extra))
	require.Equal(t, "default", ResolveOpenAIServiceTierBilling(account, "priority", "default").Billing)
}

func TestOpenAIResetWindowConfiguration(t *testing.T) {
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Extra: map[string]any{OpenAIAutoResetCreditEnabledExtraKey: true, OpenAIAutoResetCredit5hDisabledExtraKey: true, OpenAIAutoResetCredit7dThresholdExtraKey: 0.8}}
	config := ResolveOpenAIAutoResetCreditConfig(account)
	require.Equal(t, 1.0, config.Threshold5h)
	snapshot := map[string]any{"codex_5h_used_percent": 100, "codex_7d_used_percent": 79}
	require.False(t, config.triggered(snapshot, time.Now()))
	snapshot["codex_7d_used_percent"] = 80
	require.True(t, config.triggered(snapshot, time.Now()))
	snapshot["codex_7d_reset_at"] = time.Now().Add(-time.Hour).Format(time.RFC3339)
	require.False(t, config.triggered(snapshot, time.Now()))
	require.Error(t, validateOpenAIAccountOptions(account, "", map[string]any{OpenAIAutoResetCredit7dDisabledExtraKey: true}))
	require.Error(t, validateOpenAIAccountOptions(account, "", map[string]any{OpenAIAutoResetCredit7dThresholdExtraKey: 1.01}))
	account.Type = AccountTypeAPIKey
	require.False(t, ResolveOpenAIAutoResetCreditConfig(account).Enabled)
}
