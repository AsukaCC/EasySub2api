package repository

import (
	"context"
	"encoding/json"

	dbent "github.com/AsukaCC/EasySub2api/ent"
	"github.com/AsukaCC/EasySub2api/internal/service"
)

func lockAccountFingerprintSeed(ctx context.Context, client *dbent.Client, account *service.Account) error {
	rows, err := client.QueryContext(ctx, "SELECT extra FROM accounts WHERE id = $1 AND deleted_at IS NULL FOR NO KEY UPDATE", account.ID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return service.ErrAccountNotFound
	}
	var raw []byte
	if err := rows.Scan(&raw); err != nil {
		return err
	}
	current := &service.Account{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &current.Extra); err != nil {
			return err
		}
	}
	service.PreserveAccountFingerprintSeed(current, account)
	return service.ValidateAccountProtectionConfiguration(account)
}

// Ignore retired preset fields even when an older client sends a cached form.
func preserveFingerprintSeedSQL(expr string) string {
	return "((" + expr + ") - ARRAY['anti_degrade','anti_degradation','protection_scope','codex_fingerprint_seed']) || CASE WHEN extra ? 'codex_fingerprint_seed' THEN jsonb_build_object('codex_fingerprint_seed', extra->'codex_fingerprint_seed') ELSE '{}'::jsonb END"
}

func (r *accountRepository) EnsureCodexIdentitySeed(ctx context.Context, id string) (*service.Account, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	_, err = client.ExecContext(ctx, "UPDATE accounts SET extra = "+ensureCodexFingerprintSeedSQL("COALESCE(extra, '{}'::jsonb)")+", updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL AND NOT COALESCE(("+codexFingerprintSeedValidSQL("extra")+"), false)", id)
	if err != nil {
		return nil, err
	}
	if err := enqueueSchedulerOutbox(ctx, client, service.SchedulerOutboxEventAccountChanged, &id, nil, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	r.syncSchedulerAccountSnapshot(ctx, id)
	return r.GetByID(ctx, id)
}
