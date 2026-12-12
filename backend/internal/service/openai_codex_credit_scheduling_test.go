//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func codexTestAccount(id, window, balance string) Account {
	return Account{ID: id, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Concurrency: 1,
		Extra: map[string]any{
			"codex_" + window + "_used_percent":   100.0,
			"codex_" + window + "_reset_at":       time.Now().Add(time.Hour).Format(time.RFC3339),
			"auto_pause_" + window + "_threshold": 1.0,
			openaiQuotaCreditsKey:                 map[string]any{"credits": map[string]any{"balance": balance}, "fetched_at": float64(time.Now().Unix())},
		}}
}

func TestCodexCreditSchedulingMixedPool(t *testing.T) {
	for _, mode := range []string{"legacy", "batch", "advanced"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			paid := codexTestAccount("paid", "7d", "0.01")
			plan := codexTestAccount("plan", "5h", "0")
			plan.Priority = 50
			plan.Extra["codex_5h_used_percent"] = 99.0
			cfg := &config.Config{}
			cfg.Gateway.Scheduling.LoadBatchEnabled = mode == "batch"
			svc := &OpenAIGatewayService{cfg: cfg, cache: &schedulerTestGatewayCache{},
				accountRepo:        schedulerTestOpenAIAccountRepo{accounts: []Account{paid, plan}},
				concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{})}
			scheduler := newDefaultOpenAIAccountScheduler(svc, nil)
			for _, tc := range []struct {
				balance, want string
				excludePaid   bool
			}{{"0.01", "paid", false}, {"0.01", "plan", true}, {"0", "plan", false}} {
				paid.Extra[openaiQuotaCreditsKey] = codexTestAccount("paid", "7d", tc.balance).Extra[openaiQuotaCreditsKey]
				var excluded map[string]struct{}
				if tc.excludePaid {
					excluded = map[string]struct{}{"paid": {}}
				}
				require.NoError(t, svc.bindOpenAIStickySessionDuringSelection(ctx, nil, "session", paid.ID))
				var result *AccountSelectionResult
				var err error
				if mode == "advanced" {
					result, _, err = scheduler.Select(ctx, OpenAIAccountScheduleRequest{Platform: PlatformOpenAI, RequestedModel: "gpt-5.1", SessionHash: "session", StickyAccountID: paid.ID, ExcludedIDs: excluded, SubscriptionPriority: true})
				} else {
					result, err = svc.SelectAccountWithLoadAwareness(ctx, nil, "session", "gpt-5.1", excluded)
				}
				require.NoError(t, err)
				require.Equal(t, tc.want, result.Account.ID)
				if result.ReleaseFunc != nil {
					result.ReleaseFunc()
				}
			}
		})
	}
}

func TestCodexCreditSchedulingWindows(t *testing.T) {
	now := time.Now()
	until := now.Add(time.Hour)
	for _, window := range []string{"5h", "7d"} {
		a := codexTestAccount("one", window, "0.00")
		a.Extra[openaiQuotaResetCreditsKey] = map[string]any{"available_count": 10}
		svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a}}}
		pick := func() error {
			_, err := svc.SelectAccountForModel(context.Background(), nil, "", "gpt-5.1")
			return err
		}
		require.ErrorIs(t, pick(), ErrNoAvailableAccounts)
		a.Extra["codex_"+window+"_reset_at"] = now.Add(-time.Minute).Format(time.RFC3339)
		require.NoError(t, pick())
		a.Extra["codex_"+window+"_reset_at"] = until.Format(time.RFC3339)
		a.Extra[openaiQuotaCreditsKey] = openAICreditsSnapshot{Credits: &OpenAICredits{Unlimited: true}, FetchedAt: now.Unix()}
		require.NoError(t, pick())
		a.RateLimitResetAt = &until
		svc.accountRepo = schedulerTestOpenAIAccountRepo{accounts: []Account{a}}
		require.ErrorIs(t, pick(), ErrNoAvailableAccounts)
	}
}

func TestCodexCreditRefresh(t *testing.T) {
	for _, tc := range []struct {
		name, balance   string
		recovered, want bool
	}{
		{"positive", "1.25", false, true}, {"spent", "0", false, false}, {"invalid", "NaN", false, false},
		{"failed", "", false, false}, {"plan reset", "0", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := codexTestAccount("one", "5h", "3")
			a.Extra[openaiQuotaCreditsKey].(map[string]any)["fetched_at"] = time.Now().Add(-time.Hour).Unix()
			var calls atomic.Int32
			repo := &stubQuotaAccountRepo{}
			svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a}}}
			svc.codexCredits = newCodexCreditResolver(func(ctx context.Context, id string) (*OpenAIQuotaUsage, error) {
				calls.Add(1)
				if tc.balance == "" {
					return nil, errors.New("offline")
				}
				window := &OpenAIRateLimitWindow{UsedPercent: 100, LimitWindowSeconds: 18000, ResetAt: time.Now().Add(time.Hour).Unix()}
				if tc.recovered {
					window.UsedPercent = 10
				}
				return &OpenAIQuotaUsage{Credits: &OpenAICredits{Balance: &tc.balance}, FetchedAt: time.Now().Unix(), RateLimit: &OpenAIRateLimit{PrimaryWindow: window}}, nil
			}, repo)
			var wg sync.WaitGroup
			for range 10 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					got, err := svc.SelectAccountForModel(context.Background(), nil, "", "gpt-5.1")
					if (got != nil) != tc.want || (!tc.want && !errors.Is(err, ErrNoAvailableAccounts)) {
						t.Errorf("selected=%v err=%v", got != nil, err)
					}
				}()
			}
			wg.Wait()
			require.EqualValues(t, 1, calls.Load())
			if tc.want {
				require.Contains(t, repo.extraUpdates[a.ID], openaiQuotaCreditsKey)
			}
		})
	}
}

func TestCodexCreditPreviousResponse(t *testing.T) {
	ctx := context.Background()
	group := "group"
	a := codexTestAccount("one", "7d", "0")
	a.Extra["openai_oauth_responses_websockets_v2_enabled"] = true
	cache := &stubGatewayCache{}
	store := NewOpenAIWSStateStore(cache)
	svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a}}, cache: cache, cfg: newOpenAIWSV2TestConfig(), openaiWSStateStore: store}
	require.NoError(t, store.BindResponseAccount(ctx, group, "resp_credit", a.ID, time.Hour))
	got, err := svc.SelectAccountByPreviousResponseID(ctx, &group, "resp_credit", "gpt-5.1", nil, false)
	require.NoError(t, err)
	require.Nil(t, got)
	delete(a.Extra, openaiQuotaCreditsKey)
	svc.codexCredits = newCodexCreditResolver(func(context.Context, string) (*OpenAIQuotaUsage, error) {
		return &OpenAIQuotaUsage{Credits: &OpenAICredits{Unlimited: true}, FetchedAt: time.Now().Unix()}, nil
	}, nil)
	got, err = svc.SelectAccountByPreviousResponseID(ctx, &group, "resp_credit", "gpt-5.1", nil, false)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, a.ID, got.Account.ID)
	got.ReleaseFunc()
}

func TestCodexCreditSchedulingRespectsUpstream429(t *testing.T) {
	ctx := context.Background()
	a := codexTestAccount("one", "7d", "12.50")
	a.Credentials = map[string]any{accountSchedulingThresholdCredentialKey: 90}
	repo := &oauth429RateLimitRepo{}
	limits := NewRateLimitService(repo, &config.Config{}, nil)
	limits.settingService = &SettingService{}
	svc := &OpenAIGatewayService{rateLimitService: limits, accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a}}}
	limits.SetAccountRuntimeBlocker(svc)
	selected, err := svc.SelectAccountForModel(ctx, nil, "", "gpt-5.1")
	require.NoError(t, err)
	headers := http.Header{}
	headers.Set("x-codex-primary-used-percent", "100")
	headers.Set("x-codex-primary-window-minutes", "10080")
	headers.Set("x-codex-primary-reset-after-seconds", "3600")
	svc.handleOpenAIAccountUpstreamError(ctx, selected, http.StatusTooManyRequests, headers, nil)
	require.Equal(t, 1, repo.setRateLimitedCalls)
	require.Equal(t, 100.0, repo.quotaUpdates["codex_7d_used_percent"])
	_, err = svc.SelectAccountForModel(ctx, nil, "", "gpt-5.1")
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
	svc.ClearAccountSchedulingBlock(a.ID)
	_, err = svc.SelectAccountForModel(ctx, nil, "", "gpt-5.1")
	require.NoError(t, err)
}

func TestCodexCreditInheritedPause(t *testing.T) {
	ctx := withOpenAIQuotaAutoPauseSettings(context.Background(), OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: .95, DefaultThreshold7d: .95})
	for _, window := range []string{"5h", "7d"} {
		t.Run(window, func(t *testing.T) {
			a := codexTestAccount("credit", window, "67654.30")
			a.Extra["codex_"+window+"_used_percent"] = 96.0
			delete(a.Extra, "auto_pause_"+window+"_threshold")
			plan := codexTestAccount("other", "5h", "0")
			plan.Priority = 10
			plan.Extra["codex_5h_used_percent"] = 20.0
			svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a, plan}}}
			pick := func(want string) {
				t.Helper()
				got, err := svc.SelectAccountForModel(ctx, nil, "", "gpt-6.2-sol")
				require.NoError(t, err)
				require.Equal(t, want, got.ID)
			}
			pick(a.ID)
			a.Extra["auto_pause_"+window+"_threshold"] = .95
			pick(plan.ID)
			delete(a.Extra, "auto_pause_"+window+"_threshold")
			a.Extra[openaiQuotaCreditsKey].(map[string]any)["fetched_at"] = time.Now().Add(-30 * time.Minute).Unix()
			pick(plan.ID)
			var calls atomic.Int32
			svc.codexCredits = newCodexCreditResolver(func(context.Context, string) (*OpenAIQuotaUsage, error) {
				calls.Add(1)
				balance := "67654.30"
				return &OpenAIQuotaUsage{Credits: &OpenAICredits{Balance: &balance}, FetchedAt: time.Now().Unix()}, nil
			}, nil)
			pick(a.ID)
			pick(a.ID)
			require.EqualValues(t, 1, calls.Load())
			a.Extra[openaiQuotaCreditsKey] = codexTestAccount("zero", window, "0").Extra[openaiQuotaCreditsKey]
			pick(plan.ID)
		})
	}
}

func TestCodexCreditRefreshRechecksPause(t *testing.T) {
	ctx := withOpenAIQuotaAutoPauseSettings(context.Background(), OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: .95})
	for _, tc := range []struct {
		used          float64
		balance, want string
	}{
		{96, "0", "other"}, {96, "1", "credit"}, {10, "0", "credit"}, {100, "1", "credit"},
	} {
		a := codexTestAccount("credit", "5h", "5")
		a.Extra["codex_5h_used_percent"] = 96.0
		delete(a.Extra, "auto_pause_5h_threshold")
		delete(a.Extra, openaiQuotaCreditsKey)
		other := codexTestAccount("other", "5h", "0")
		other.Extra["codex_5h_used_percent"] = 10.0
		other.Priority = 10
		svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a, other}}}
		svc.codexCredits = newCodexCreditResolver(func(context.Context, string) (*OpenAIQuotaUsage, error) {
			window := &OpenAIRateLimitWindow{UsedPercent: tc.used, LimitWindowSeconds: 18000, ResetAfterSeconds: 3600}
			return &OpenAIQuotaUsage{
				Credits: &OpenAICredits{Balance: &tc.balance}, FetchedAt: time.Now().Unix(),
				RateLimit: &OpenAIRateLimit{PrimaryWindow: window},
			}, nil
		}, nil)
		got, err := svc.SelectAccountForModel(ctx, nil, "", "gpt-6.2-sol")
		require.NoError(t, err)
		require.Equal(t, tc.want, got.ID, "refreshed usage %v, balance %s", tc.used, tc.balance)
	}
}

func TestCodexCreditEligibilityGuards(t *testing.T) {
	ctx := withOpenAIQuotaAutoPauseSettings(context.Background(), OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: .95})
	a := codexTestAccount("one", "5h", "10")
	delete(a.Extra, "auto_pause_5h_threshold")
	a.Extra["codex_5h_used_percent"] = 96.0
	pause := func(want bool) {
		t.Helper()
		paused, _ := shouldAutoPauseOpenAIAccountByQuota(ctx, &a)
		require.Equal(t, want, paused)
	}
	pause(false)
	a.Extra["codex_7d_used_percent"] = 85.0
	a.Extra["auto_pause_7d_threshold"] = .8
	pause(true)
	a.Extra["codex_5h_used_percent"] = 100.0
	pause(true)
	a.Extra["auto_pause_7d_disabled"] = true
	pause(false)
	a.Extra[openaiQuotaCreditsKey] = codexTestAccount("zero", "5h", "0").Extra[openaiQuotaCreditsKey]
	pause(true)
	a.Extra[openaiQuotaCreditsKey] = codexTestAccount("one", "5h", "10").Extra[openaiQuotaCreditsKey]
	a.Extra["codex_5h_used_percent"] = 96.0
	a.Credentials = map[string]any{"email": "different@example.com"}
	a.Extra["email"] = "sample@example.com"
	pause(true)
	a.Credentials = nil
	parent := "parent"
	a.ParentAccountID = &parent
	pause(true)
	a.ParentAccountID = nil
	a.Type = AccountTypeAPIKey
	pause(true)
}

func TestCodexCreditPriorityUsesNormalRanking(t *testing.T) {
	a := codexTestAccount("credit", "7d", "12")
	plan := codexTestAccount("other", "5h", "0")
	plan.Extra["codex_5h_used_percent"] = 20.0
	plan.Priority = 8
	for _, tc := range []struct {
		priority int
		want     string
	}{{5, a.ID}, {10, plan.ID}} {
		a.Priority = tc.priority
		svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a, plan}}}
		got, err := svc.SelectAccountForModel(context.Background(), nil, "", "gpt-6.2-sol")
		require.NoError(t, err)
		require.Equal(t, tc.want, got.ID)
	}
}

func TestCodexCreditPreviousResponseInheritedPause(t *testing.T) {
	ctx := context.Background()
	group := "group"
	a := codexTestAccount("one", "5h", "0")
	delete(a.Extra, "auto_pause_5h_threshold")
	a.Extra["codex_5h_used_percent"] = 96.0
	a.Extra["openai_oauth_responses_websockets_v2_enabled"] = true
	settings := NewSettingService(newRuntimeSettingRepoStub(), &config.Config{})
	settings.SetOpenAIQuotaAutoPauseSettings(OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: .95})
	cache := &stubGatewayCache{}
	store := NewOpenAIWSStateStore(cache)
	svc := &OpenAIGatewayService{
		accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a}}, settingService: settings,
		cache: cache, cfg: newOpenAIWSV2TestConfig(), openaiWSStateStore: store,
	}
	require.NoError(t, store.BindResponseAccount(ctx, group, "resp_credit", a.ID, time.Hour))
	pick := func() *AccountSelectionResult {
		t.Helper()
		got, err := svc.SelectAccountByPreviousResponseID(ctx, &group, "resp_credit", "gpt-6.2-sol", nil, false)
		require.NoError(t, err)
		return got
	}
	require.Nil(t, pick())
	a.Extra[openaiQuotaCreditsKey] = codexTestAccount("one", "5h", "2").Extra[openaiQuotaCreditsKey]
	got := pick()
	require.NotNil(t, got)
	require.Equal(t, a.ID, got.Account.ID)
	got.ReleaseFunc()
}

func TestCodexCreditPlanToGlobalFallback(t *testing.T) {
	a := codexTestAccount("credit", "5h", "0")
	delete(a.Extra, "auto_pause_5h_threshold")
	delete(a.Extra, openaiQuotaCreditsKey)
	other := codexTestAccount("other", "5h", "0")
	other.Priority = 10
	other.Extra["codex_5h_used_percent"] = 20.0
	svc := &OpenAIGatewayService{accountRepo: schedulerTestOpenAIAccountRepo{accounts: []Account{a, other}}}
	var probes atomic.Int32
	svc.codexCredits = newCodexCreditResolver(func(context.Context, string) (*OpenAIQuotaUsage, error) {
		probes.Add(1)
		balance := "67654"
		return &OpenAIQuotaUsage{Credits: &OpenAICredits{Balance: &balance}, FetchedAt: time.Now().Unix()}, nil
	}, nil)
	pick := func(used, threshold float64, want string) {
		t.Helper()
		a.Extra["codex_5h_used_percent"] = used
		ctx := withOpenAIQuotaAutoPauseSettings(context.Background(), OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: threshold})
		got, err := svc.SelectAccountForModel(ctx, nil, "", "gpt-6.2-sol")
		require.NoError(t, err)
		require.Equal(t, want, got.ID, "usage %v, threshold %v", used, threshold)
	}
	pick(94, .95, a.ID)
	require.Zero(t, probes.Load())
	pick(96, .95, a.ID)
	pick(100, .95, a.ID)
	require.EqualValues(t, 1, probes.Load())
	a.Extra[openaiQuotaCreditsKey] = codexTestAccount(a.ID, "5h", "0").Extra[openaiQuotaCreditsKey]
	pick(100, .95, other.ID)
	pick(96, .95, other.ID)
	pick(96, .99, a.ID)
	pick(10, .95, a.ID)
	require.EqualValues(t, 1, probes.Load())
}

func TestCodexCreditPlatformThreshold(t *testing.T) {
	accountSchedulingThresholdsSF.Forget(SettingKeyAccountSchedulingThresholds)
	accountSchedulingThresholdsCache.Store(&cachedAccountSchedulingThresholds{})
	t.Cleanup(func() { accountSchedulingThresholdsCache.Store(&cachedAccountSchedulingThresholds{}) })
	settings := newMockSettingRepo()
	settings.data[SettingKeyAccountSchedulingThresholds] = `{"openai":95}`
	repo := &rateLimitAccountRepoStub{}
	limits := NewRateLimitService(repo, &config.Config{}, nil)
	limits.SetSettingService(NewSettingService(settings, &config.Config{}))
	svc := &OpenAIGatewayService{rateLimitService: limits}
	svc.codexCredits = newCodexCreditResolver(func(context.Context, string) (*OpenAIQuotaUsage, error) {
		return nil, errors.New("offline")
	}, nil)
	ctx := svc.withCodexCreditPass(context.Background())
	a := codexTestAccount("one", "5h", "10")
	a.Extra["codex_5h_used_percent"] = 96.0
	require.False(t, svc.isOpenAIAccountBlockedBySchedulingThreshold(ctx, &a))
	delete(a.Extra, openaiQuotaCreditsKey)
	require.True(t, svc.isOpenAIAccountBlockedBySchedulingThreshold(ctx, &a))
	require.Zero(t, repo.tempCalls)
	a.Extra[openaiQuotaCreditsKey] = codexTestAccount(a.ID, "5h", "0").Extra[openaiQuotaCreditsKey]
	require.True(t, svc.isOpenAIAccountBlockedBySchedulingThreshold(ctx, &a))
	require.Equal(t, 1, repo.tempCalls)
}
