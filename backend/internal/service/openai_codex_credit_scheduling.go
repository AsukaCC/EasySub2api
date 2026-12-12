package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/patrickmn/go-cache"
	"golang.org/x/sync/singleflight"
)

const (
	codexCreditTTL          = 5 * time.Minute
	codexCreditRetry        = 30 * time.Second
	codexCreditProbeTimeout = 3 * time.Second
)

// An old usage sample can still identify an exhausted weekly window. Once its
// reset passes it must no longer require credits for the account.
func codexPlanExhausted(a *Account, now time.Time) bool {
	if a == nil || !a.IsOpenAIOAuth() || a.IsCredentialShadow() || len(a.Extra) == 0 {
		return false
	}
	for _, window := range []string{"5h", "7d"} {
		if readOpenAIQuotaUsedPercent(a.Extra, window) >= 100 && !openAIQuotaWindowReset(a.Extra, window, now) {
			return openAICodexSnapshotIdentityTrusted(a)
		}
	}
	return false
}

func codexCreditStatus(snapshot openAICreditsSnapshot, now time.Time) (positive, known bool) {
	age := now.Sub(time.Unix(snapshot.FetchedAt, 0))
	c := snapshot.Credits
	if c == nil || age < 0 || age >= codexCreditTTL {
		return false, false
	}
	if c.Unlimited {
		return true, true
	}
	if c.Balance == nil {
		return false, false
	}
	balance, err := strconv.ParseFloat(strings.TrimSpace(*c.Balance), 64)
	if err != nil || math.IsNaN(balance) || math.IsInf(balance, 0) {
		return false, false
	}
	return balance > 0, true
}

func codexCreditSnapshot(a *Account) openAICreditsSnapshot {
	raw := a.Extra[openaiQuotaCreditsKey]
	if snapshot, ok := raw.(openAICreditsSnapshot); ok {
		return snapshot
	}
	var snapshot openAICreditsSnapshot
	if raw != nil {
		data, err := json.Marshal(raw)
		if err != nil || json.Unmarshal(data, &snapshot) != nil {
			return openAICreditsSnapshot{}
		}
	}
	return snapshot
}

type codexCreditResolver struct {
	query  func(context.Context, string) (*OpenAIQuotaUsage, error)
	repo   AccountRepository
	cache  *cache.Cache
	flight singleflight.Group
}

func newCodexCreditResolver(query func(context.Context, string) (*OpenAIQuotaUsage, error), repo AccountRepository) *codexCreditResolver {
	return &codexCreditResolver{query: query, repo: repo, cache: cache.New(codexCreditTTL, codexCreditTTL)}
}

// Keep observations, not a schedulable flag: hard limits and newer usage headers
// must always win over a recent successful credit probe.
type codexCreditObservation struct {
	snapshot openAICreditsSnapshot
	windows  map[string]any
}

func (o codexCreditObservation) withUsage(a *Account) *Account {
	if len(o.windows) == 0 || parseExtraTime(a.Extra["codex_usage_updated_at"]).Unix() > o.snapshot.FetchedAt {
		return a
	}
	updated := *a
	updated.Extra = make(map[string]any, len(a.Extra)+len(o.windows))
	mergeAccountExtra(&updated, a.Extra)
	mergeAccountExtra(&updated, o.windows)
	return &updated
}

func (r *codexCreditResolver) refresh(ctx context.Context, id string) codexCreditObservation {
	result := r.flight.DoChan(id, func() (any, error) {
		if value, ok := r.cache.Get(id); ok {
			return value, nil
		}
		probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), codexCreditProbeTimeout)
		defer cancel()
		usage, err := r.query(probeCtx, id)
		var obs codexCreditObservation
		if err != nil || usage == nil {
			r.cache.Set(id, obs, codexCreditRetry)
			return obs, nil
		}
		now := time.Now()
		obs.snapshot = openAICreditsSnapshot{Credits: usage.Credits, FetchedAt: usage.FetchedAt}
		obs.windows = buildOpenAIAutoResetUsageUpdates(usage, now)
		_, known := codexCreditStatus(obs.snapshot, now)
		ttl := codexCreditRetry
		if known {
			ttl = time.Unix(usage.FetchedAt, 0).Add(codexCreditTTL).Sub(now)
		}
		if r.repo != nil && (known || len(obs.windows) > 0) {
			updates := make(map[string]any, len(obs.windows)+1)
			for k, v := range obs.windows {
				updates[k] = v
			}
			if known {
				updates[openaiQuotaCreditsKey] = obs.snapshot
			}
			if err := r.repo.UpdateExtra(probeCtx, id, updates); err != nil {
				slog.Warn("codex_credit_snapshot_write_failed", "account_id", id, "error", err)
			}
		}
		r.cache.Set(id, obs, ttl)
		return obs, nil
	})
	select {
	case <-ctx.Done():
		return codexCreditObservation{}
	case res := <-result:
		observation, _ := res.Val.(codexCreditObservation)
		return observation
	}
}

type codexCreditPassKey struct{}

// Share one probe budget across groups, sticky selection and DB rechecks.
type codexCreditPass struct {
	resolver *codexCreditResolver
	deadline time.Time
	probes   int
}

func (s *OpenAIGatewayService) withCodexCreditPass(ctx context.Context) context.Context {
	if s == nil || s.codexCredits == nil || ctx.Value(codexCreditPassKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, codexCreditPassKey{}, &codexCreditPass{resolver: s.codexCredits})
}

// Only look up credits after a quota gate would otherwise reject the account.
// A refresh can also reveal that the plan has already reset.
func resolveCodexCredits(ctx context.Context, a *Account, now time.Time) (updated *Account, positive, known bool) {
	if positive, known := codexCreditStatus(codexCreditSnapshot(a), now); known {
		return a, positive, true
	}
	pass, _ := ctx.Value(codexCreditPassKey{}).(*codexCreditPass)
	if pass == nil || ctx.Err() != nil {
		return a, false, false
	}
	obs := pass.observe(ctx, a.ID, now)
	positive, known = codexCreditStatus(obs.snapshot, time.Now())
	return obs.withUsage(a), positive, known
}

func (pass *codexCreditPass) observe(ctx context.Context, id string, now time.Time) codexCreditObservation {
	if value, ok := pass.resolver.cache.Get(id); ok {
		observation, _ := value.(codexCreditObservation)
		return observation
	}
	// Bound the aggregate wait even if a large pool has no credit snapshots.
	if pass.deadline.IsZero() {
		pass.deadline = now.Add(codexCreditProbeTimeout)
	}
	if pass.probes >= 4 || !now.Before(pass.deadline) {
		return codexCreditObservation{}
	}
	pass.probes++
	probeCtx, cancel := context.WithDeadline(ctx, pass.deadline)
	defer cancel()
	return pass.resolver.refresh(probeCtx, id)
}
