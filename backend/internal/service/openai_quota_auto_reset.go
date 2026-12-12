package service

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	infraerrors "github.com/AsukaCC/EasySub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

func (s *OpenAIQuotaService) acquireResetLock(ctx context.Context, id string) (func(), error) {
	key, owner := "openai:reset-credit:"+id, uuid.NewString()
	acquired, err := s.resetLocks.TryAcquireLeaderLock(ctx, key, owner, 2*time.Minute)
	if err != nil {
		return nil, err
	}
	if !acquired {
		return nil, infraerrors.New(http.StatusConflict, "OPENAI_RESET_BUSY", "a reset is already in progress")
	}
	return func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.resetLocks.ReleaseLeaderLock(releaseCtx, key, owner)
	}, nil
}

func (config OpenAIAutoResetCreditConfig) triggered(extra map[string]any, now time.Time) bool {
	if !config.Enabled {
		return false
	}
	if !config.Disabled5h {
		if used, ok := resolveOpenAIQuotaUtilization(extra, "5h", now); ok && used >= config.Threshold5h {
			return true
		}
	}
	if !config.Disabled7d {
		if used, ok := resolveOpenAIQuotaUtilization(extra, "7d", now); ok && used >= config.Threshold7d {
			return true
		}
	}
	return false
}

// Called off the request path when a throttled snapshot has been persisted.
func (s *OpenAIGatewayService) checkOpenAIAutoReset(id string, snapshot map[string]any) {
	quota := s.autoResetQuota
	if quota == nil || quota.resetLocks == nil || s.rateLimitService == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var candidate *Account
	var err error
	if s.schedulerSnapshot != nil {
		candidate, err = s.schedulerSnapshot.GetAccount(ctx, id)
	} else {
		candidate, err = s.accountRepo.GetByID(ctx, id)
	}
	if err != nil || !ResolveOpenAIAutoResetCreditConfig(candidate).triggered(snapshot, time.Now()) {
		return
	}
	release, err := quota.acquireResetLock(ctx, id)
	if err != nil {
		return
	}
	defer release()
	if err = s.autoResetOpenAICredit(ctx, id, snapshot); err != nil {
		slog.Warn("openai_auto_reset_failed", "account_id", id, "error", err)
	}
}

func (s *OpenAIGatewayService) autoResetOpenAICredit(ctx context.Context, id string, snapshot map[string]any) error {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	config := ResolveOpenAIAutoResetCreditConfig(account)
	if !config.triggered(snapshot, time.Now()) || account.Status != StatusActive || !account.Schedulable {
		return nil
	}
	quota := s.autoResetQuota
	// Keep this lease until expiry, including after an ambiguous upstream timeout.
	acquired, err := quota.resetLocks.TryAcquireLeaderLock(ctx, "openai:auto-reset-backoff:"+id, uuid.NewString(), 3*time.Minute)
	if err != nil || !acquired {
		return err
	}
	usage, err := quota.QueryUsage(ctx, id)
	if err != nil {
		return err
	}
	if usage == nil || usage.resetCreditID == "" || usage.RateLimitResetCredits == nil || usage.RateLimitResetCredits.AvailableCount < 1 {
		return nil
	}
	now := time.Now()
	if !config.triggered(buildOpenAIAutoResetUsageUpdates(usage, now), now) {
		return nil
	}
	result, err := quota.redeemResetCredit(ctx, id, usage.resetCreditID)
	if err != nil {
		return err
	}
	if result.WindowsReset <= 0 {
		return nil
	}
	if _, err = s.rateLimitService.RecoverAccountState(ctx, id, AccountRecoveryOptions{InvalidateToken: true}); err != nil {
		return err
	}
	s.ClearAccountSchedulingBlock(id)
	refreshed, err := quota.QueryUsage(ctx, id)
	if err != nil {
		return err
	}
	if updates := buildOpenAIAutoResetUsageUpdates(refreshed, time.Now()); len(updates) > 0 {
		if err = s.accountRepo.UpdateExtra(ctx, id, updates); err != nil {
			return err
		}
	}
	return quota.CacheResetCreditsSnapshot(ctx, id, refreshed.RateLimitResetCredits)
}
