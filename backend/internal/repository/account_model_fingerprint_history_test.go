package repository

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/AsukaCC/EasySub2api/ent"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestModelFingerprintHistoryPaginationAndExpiry(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &accountRepository{sql: db}
	started := time.Now().Add(-6 * 24 * time.Hour)
	finished := started.Add(time.Minute)
	snapshot := service.ModelFingerprintSnapshot{ID: "job", StartedAt: started, FinishedAt: &finished, ExpiresAt: finished, Status: "completed", SamplingMode: "independent"}
	body, _ := json.Marshal([]service.ModelFingerprintSnapshot{snapshot})
	mock.ExpectQuery(`(?s)WITH filtered AS.*started_at > \$2.*ORDER BY started_at DESC, id DESC LIMIT \$3 OFFSET \$4.*count\(\*\).*jsonb_agg`).WithArgs("account", sqlmock.AnyArg(), 10, 10).
		WillReturnRows(sqlmock.NewRows([]string{"count", "snapshots"}).AddRow(11, body))
	page, err := repo.ListModelFingerprintHistory(context.Background(), "account", 2, 10)
	require.NoError(t, err)
	require.Equal(t, 11, page.Total)
	require.Len(t, page.Items, 1)
	require.Equal(t, "job", page.Items[0].ID)
	mock.ExpectQuery(`(?s)WITH filtered AS`).WithArgs("account", sqlmock.AnyArg(), 100, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count", "snapshots"}).AddRow(0, []byte(`[]`)))
	page, err = repo.ListModelFingerprintHistory(context.Background(), "account", -1, 1000)
	require.NoError(t, err)
	require.Empty(t, page.Items)
	require.Equal(t, 0, page.Total)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModelFingerprintSchedulePersistsWindow(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := &accountRepository{sql: db}
	plan := &service.ModelFingerprintSchedule{
		AccountID: "account", UserID: "admin", Enabled: true, NextRunAt: time.Now().UTC(),
		Options:     service.ModelFingerprintOptions{APIKeyID: "key", Model: "model", Protocol: "chat"},
		Window:      &service.ModelFingerprintTimeWindow{StartHour: 9, EndHour: 18, Timezone: "Asia/Shanghai"},
		TestsPerDay: 3,
	}
	body := `{"api_key_id":"key","model_id":"model","protocol":"chat","reasoning_effort":"","time_window":{"start_hour":9,"end_hour":18,"timezone":"Asia/Shanghai"},"tests_per_day":3}`
	mock.ExpectExec(`(?s)INSERT INTO model_fingerprint_schedules.*options=EXCLUDED.options`).
		WithArgs(plan.AccountID, plan.UserID, plan.Enabled, body, plan.NextRunAt).WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.SetModelFingerprintSchedule(context.Background(), plan))
	mock.ExpectQuery(`SELECT user_id, enabled, options, next_run_at FROM model_fingerprint_schedules`).WithArgs("account").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "enabled", "options", "next_run_at"}).AddRow("admin", true, []byte(body), plan.NextRunAt))
	loaded, err := repo.GetModelFingerprintSchedule(context.Background(), "account")
	require.NoError(t, err)
	require.Equal(t, plan, loaded)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModelFingerprintHistoryCleanupOnlyTargetsFingerprintRecords(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &accountRepository{sql: db}
	now := time.Now()
	mock.ExpectExec(`(?s)DELETE FROM usage_logs.*request_type=6 AND request_id LIKE 'fingerprint:%' AND actual_cost = 0 AND created_at <= \$1.*LIMIT 5000`).WithArgs(now.Add(-7 * 24 * time.Hour)).WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`(?s)DELETE FROM model_fingerprint_runs.*started_at <= \$1.*LIMIT 1000`).WithArgs(now.Add(-7 * 24 * time.Hour)).WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.CleanupModelFingerprintHistory(context.Background(), now))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModelFingerprintScheduleOnlyLoadsActiveAdminPlans(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &accountRepository{sql: db}
	now := time.Now()
	mock.ExpectQuery(`(?s)SELECT s.account_id.*s.enabled AND s.next_run_at <= \$1.*a.deleted_at IS NULL AND a.status='active'.*u.deleted_at IS NULL AND u.status='active' AND u.role='admin'.*ORDER BY s.next_run_at, s.account_id LIMIT 100`).WithArgs(now).
		WillReturnRows(sqlmock.NewRows([]string{"account_id", "user_id", "options", "next_run_at"}).AddRow("account", "admin", []byte(`{"model_id":"gpt-6-astra","protocol":"chat","reasoning_effort":"low"}`), now))
	plans, err := repo.ListDueModelFingerprints(context.Background(), now)
	require.NoError(t, err)
	require.Len(t, plans, 1)
	require.Equal(t, "admin", plans[0].UserID)
	require.Equal(t, "low", plans[0].Options.ReasoningEffort)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestScopedAdminFingerprintScheduleUsesAccountTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })
	mock.ExpectBegin()
	tx, err := client.Tx(context.Background())
	require.NoError(t, err)
	ctx := dbent.NewTxContext(context.Background(), tx)
	mock.ExpectExec("INSERT INTO model_fingerprint_schedules").WillReturnError(context.Canceled)
	mock.ExpectRollback()
	// No base executor: a schedule must always participate in the caller's transaction.
	repo := &accountRepository{}
	err = repo.SetModelFingerprintSchedule(ctx, &service.ModelFingerprintSchedule{AccountID: "account", UserID: "admin"})
	require.ErrorIs(t, err, context.Canceled)
	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}
