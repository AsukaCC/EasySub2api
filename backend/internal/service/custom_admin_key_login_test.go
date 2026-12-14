//go:build unit

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/AsukaCC/EasySub2api/ent"
	"github.com/AsukaCC/EasySub2api/internal/pkg/adminaccess"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestScopedAdminLoginPatch(t *testing.T) {
	for _, tc := range []struct{ name, permission, group, patch, reason string }{
		{"partial", "accounts.login.write", "visible", `{"login_password":"new","login_totp_secret":"my======"}`, ""},
		{"clear", "accounts.login.write", "visible", `{"login_password":""}`, ""},
		{"read only", "accounts.login.read", "visible", `{"login_password":"new"}`, "SCOPED_ACCOUNT_FORBIDDEN"},
		{"wrong permission", "accounts.credentials", "visible", `{"login_username":"new"}`, "SCOPED_ACCOUNT_FORBIDDEN"},
		{"mixed fields", "accounts.login.write", "visible", `{"login_username":"new","api_key":"other"}`, "SCOPED_ACCOUNT_FORBIDDEN"},
		{"other group", "accounts.login.write", "hidden", `{"login_username":"new"}`, "SCOPED_ACCOUNT_NOT_FOUND"},
		{"invalid code", "accounts.login.write", "visible", `{"login_totp_secret":"!"}`, "INVALID_ACCOUNT_TOTP"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			t.Cleanup(func() { _ = client.Close() })
			account := &Account{ID: "one", Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, GroupIDs: []string{"visible"}, Credentials: map[string]any{"login_username": "name", "login_password": "previous", "access_token": "existing", "base_url": "https://example.com", "model_mapping": map[string]any{"alias": "upstream"}}}
			repo := &accountRepoStubForBulkUpdate{getByIDAccounts: map[string]*Account{"one": account}}
			svc := &adminServiceImpl{accountRepo: repo, entClient: client}
			ctx := adminaccess.WithPrincipal(context.Background(), &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{tc.permission}, GroupIDs: []string{tc.group}, AccountTypes: []string{AccountTypeOAuth}}}}})
			mock.ExpectBegin()
			for _, q := range []string{"SELECT pg_advisory_xact_lock", "SELECT id FROM accounts", "SELECT account_id FROM account_groups"} {
				mock.ExpectExec(q).WithArgs("one").WillReturnResult(sqlmock.NewResult(0, 1))
			}
			if tc.reason == "" {
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			got, err := svc.ScopedAdminWrite(ctx, "one", "", map[string]json.RawMessage{"credentials": json.RawMessage(tc.patch)}, nil)
			if tc.reason != "" {
				requireApplicationErrorReason(t, err, tc.reason)
				require.Empty(t, repo.updatedAccounts)
			} else {
				require.NoError(t, err)
				require.Len(t, repo.updatedAccounts, 1)
				require.Equal(t, "name", got.GetCredential(AccountLoginUsernameKey))
				require.Equal(t, "existing", got.GetCredential("access_token"))
				require.Equal(t, "https://example.com", got.GetCredential("base_url"))
				require.Equal(t, map[string]any{"alias": "upstream"}, got.Credentials["model_mapping"])
				if tc.name == "clear" {
					require.Empty(t, got.GetCredential(AccountLoginPasswordKey))
				} else {
					require.Equal(t, "new", got.GetCredential(AccountLoginPasswordKey))
					require.Equal(t, "MY", got.GetCredential(AccountLoginTOTPKey))
				}
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestScopedAdminLoginInput(t *testing.T) {
	for _, raw := range []string{`null`, `123`, `false`, `"` + strings.Repeat("a", 4097) + `"`} {
		_, err := scopedAccountFieldPermissions(map[string]json.RawMessage{"credentials": json.RawMessage(`{"login_password":` + raw + `}`)}, false)
		require.Error(t, err)
	}
	_, err := scopedAccountFieldPermissions(map[string]json.RawMessage{"credentials": json.RawMessage(`{"login_username":"demo"}`)}, true)
	require.Error(t, err)
}
