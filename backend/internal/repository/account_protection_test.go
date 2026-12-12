package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/AsukaCC/EasySub2api/ent"
	"github.com/AsukaCC/EasySub2api/internal/service"
	dbmigrations "github.com/AsukaCC/EasySub2api/migrations"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestLockedSaveAllowsStandaloneFingerprint(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	a := &service.Account{ID: "a", Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Concurrency: 7, Extra: map[string]any{"anti_degradation": false}}
	const seed = "8e0d59c4-6e4d-49e4-812d-9ce7be70f097"
	raw := []byte(`{"anti_degradation":true,"anti_degrade":{"enabled":true,"mode":"legacy"},"codex_fingerprint_mode":"session","codex_fingerprint_seed":"` + seed + `"}`)
	a.Extra["codex_fingerprint_mode"] = "device"
	mock.ExpectQuery("SELECT extra FROM accounts").WithArgs("a").WillReturnRows(sqlmock.NewRows([]string{"extra"}).AddRow(raw))
	require.NoError(t, lockAccountFingerprintSeed(context.Background(), client, a))
	require.Equal(t, map[string]any{"codex_fingerprint_mode": "device", "codex_fingerprint_seed": seed}, a.Extra)
	require.NoError(t, mock.ExpectationsWereMet())
}

// Only the explicitly supplied, isolated test database is used.
func TestProtectionExtraSQLPostgres(t *testing.T) {
	dsn := os.Getenv("PROTECTION_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated PostgreSQL DSN not supplied")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("CREATE TEMP TABLE protection_accounts (extra jsonb)")
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO protection_accounts VALUES ('{"anti_degradation":true,"anti_degrade":{"enabled":true,"mode":"legacy"},"enable_tls_fingerprint":true,"codex_fingerprint_mode":"session","codex_fingerprint_seed":"original","other":1}')`)
	require.NoError(t, err)
	expression := preserveFingerprintSeedSQL("COALESCE(extra,'{}'::jsonb) || $1::jsonb")
	var raw []byte
	err = tx.QueryRow("UPDATE protection_accounts SET extra = "+expression+" RETURNING extra",
		`{"anti_degradation":false,"anti_degrade":{"enabled":false},"enable_tls_fingerprint":false,"codex_fingerprint_mode":"off","codex_fingerprint_seed":"forged","other":2,"request_integrity_mode":"enforce"}`).Scan(&raw)
	require.NoError(t, err)
	var result map[string]any
	require.NoError(t, json.Unmarshal(raw, &result))
	require.NotContains(t, result, "anti_degradation")
	require.NotContains(t, result, "anti_degrade")
	require.Equal(t, false, result["enable_tls_fingerprint"])
	require.Equal(t, "original", result["codex_fingerprint_seed"])
	require.Equal(t, "off", result["codex_fingerprint_mode"])
	require.Equal(t, float64(2), result["other"])
	require.Equal(t, "enforce", result["request_integrity_mode"])
	_, err = tx.Exec("UPDATE protection_accounts SET extra = '{}'::jsonb")
	require.NoError(t, err)
	err = tx.QueryRow("UPDATE protection_accounts SET extra = "+expression+" RETURNING extra", `{"anti_degradation":true,"anti_degrade":{"enabled":true},"codex_fingerprint_mode":"device"}`).Scan(&raw)
	require.NoError(t, err)
	result = nil
	require.NoError(t, json.Unmarshal(raw, &result))
	require.NotContains(t, result, "anti_degradation")
	require.NotContains(t, result, "anti_degrade")
	require.Equal(t, "device", result["codex_fingerprint_mode"])
}

func TestProtectionRetirementMigrationPostgres(t *testing.T) {
	dsn := os.Getenv("PROTECTION_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated PostgreSQL DSN not supplied")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TEMP TABLE accounts(id int, platform text, type text, concurrency int default 9, extra jsonb, updated_at timestamptz, deleted_at timestamptz);
 CREATE TEMP TABLE scheduler_outbox(event_type text, account_id int);
 INSERT INTO accounts(id,platform,type,extra) VALUES
 (1,'openai','oauth','{"anti_degradation":true,"protection_scope":"legacy","anti_degrade":{"enabled":true,"mode":"legacy","prev":{"enable_tls_fingerprint":null,"tls_fingerprint_builtin":null,"tls_fingerprint_profile_id":null,"codex_fingerprint_mode":"off"}},"codex_fingerprint_mode":"session","codex_fingerprint_seed":"original","enable_tls_fingerprint":true,"tls_fingerprint_builtin":"nodejs24","extra_data":null}'),
 (2,'openai','oauth','{"anti_degrade":{"enabled":true,"mode":"mode1","policy_version":3,"prev":{"enable_tls_fingerprint":true,"tls_fingerprint_profile_id":"manual"}},"codex_fingerprint_mode":"device","enable_tls_fingerprint":false}'),
 (3,'openai','oauth','{"anti_degradation":true,"anti_degrade":{"mode":"generic","enabled":true},"request_integrity_mode":"off","enable_tls_fingerprint":true}'),
 (4,'anthropic','oauth','{"enable_tls_fingerprint":true}');`)
	require.NoError(t, err)
	migration, err := dbmigrations.FS.ReadFile("293_retire_account_protection.sql")
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err = tx.Exec(string(migration))
		require.NoError(t, err)
	}
	var got []byte
	require.NoError(t, tx.QueryRow(`SELECT jsonb_agg(extra ORDER BY id) FROM accounts WHERE concurrency = 9`).Scan(&got))
	require.JSONEq(t, `[{"codex_fingerprint_mode":"session","codex_fingerprint_seed":"original","request_integrity_mode":"observe","extra_data":null},
 {"codex_fingerprint_mode":"device","request_integrity_mode":"enforce","enable_tls_fingerprint":true,"tls_fingerprint_profile_id":"manual"},
 {"request_integrity_mode":"off","enable_tls_fingerprint":true},{"enable_tls_fingerprint":true}]`, string(got))
	var ids string
	require.NoError(t, tx.QueryRow(`SELECT string_agg(account_id::text,',' ORDER BY account_id) FROM scheduler_outbox WHERE event_type='account_changed'`).Scan(&ids))
	require.Equal(t, "1,2,3", ids)
}
