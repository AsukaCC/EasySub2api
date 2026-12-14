//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AsukaCC/EasySub2api/internal/handler/dto"
	"github.com/AsukaCC/EasySub2api/internal/pkg/adminaccess"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type loginCredentialsAdminStub struct {
	service.AdminService
	account *service.Account
	parent  *service.Account
}

func (s *loginCredentialsAdminStub) GetAccount(_ context.Context, id string) (*service.Account, error) {
	if s.parent != nil && id == s.parent.ID {
		return s.parent, nil
	}
	return s.account, nil
}

func TestAccountLoginCredentialsDedicatedReadAndRedaction(t *testing.T) {
	account := &service.Account{ID: "42000000-0000-0000-0000-000000000042", Credentials: map[string]any{
		"access_token": "upstream-token", "login_username": "user@example.com", "login_password": " password ", "login_totp_secret": "JBSWY3DPEHPK3PXP",
	}}
	redacted, status := dto.RedactCredentials(account.Credentials)
	require.Empty(t, redacted)
	require.True(t, status["has_login_password"])
	require.True(t, status["has_login_totp_secret"])
	h := &AccountHandler{adminService: &loginCredentialsAdminStub{account: account}}
	router := gin.New()
	router.GET("/accounts/:id/login-credentials", h.GetLoginCredentials)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/accounts/"+account.ID+"/login-credentials", nil))
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.Equal(t, " password ", gjson.GetBytes(recorder.Body.Bytes(), "data.login_password").String())
	require.Equal(t, "JBSWY3DPEHPK3PXP", gjson.GetBytes(recorder.Body.Bytes(), "data.login_totp_secret").String())
	require.NotContains(t, recorder.Body.String(), "upstream-token")
}

func TestScopedAdminLoginRead(t *testing.T) {
	const id = "42000000-0000-0000-0000-000000000042"
	const base = "/api/v1/admin/accounts/"
	parentID := "42000000-0000-0000-0000-000000000043"
	account := &service.Account{ID: id, Type: "oauth", Platform: "openai", GroupIDs: []string{"selected"}, Credentials: map[string]any{
		"login_username": "test-login", "login_password": "test-password", "login_totp_secret": "test-secret", "access_token": "excluded-token",
	}}
	parent := &service.Account{ID: parentID, Type: "oauth", Platform: "openai", GroupIDs: []string{"other"}}
	h := &AccountHandler{adminService: &loginCredentialsAdminStub{account: account, parent: parent}}
	read := adminaccess.Rule{Permissions: []string{"accounts.login.read"}, AccountTypes: []string{"oauth"}, Platforms: []string{"openai"}, GroupIDs: []string{"selected"}}
	write := adminaccess.Rule{Permissions: []string{"accounts.login.write", "accounts.read", "accounts.credentials"}, AccountTypes: []string{"oauth"}, AllGroups: true}
	principal := &adminaccess.Principal{Policy: adminaccess.Policy{Rules: []adminaccess.Rule{read}}}
	router := gin.New()
	router.Use(h.ScopedAdminKeyAccounts)
	router.GET(base+":id/login-credentials", func(*gin.Context) { t.Fatal("scoped request reached unrestricted route") })
	request := func(want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, base+id+"/login-credentials", nil)
		router.ServeHTTP(rec, req.WithContext(adminaccess.WithPrincipal(req.Context(), principal)))
		require.Equal(t, want, rec.Code)
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		require.NotContains(t, rec.Body.String(), "excluded-token")
		if want == http.StatusOK {
			require.JSONEq(t, `{"login_username":"test-login","login_password":"test-password","login_totp_secret":"test-secret"}`, gjson.GetBytes(rec.Body.Bytes(), "data").Raw)
		} else {
			require.NotContains(t, rec.Body.String(), "test-")
		}
	}
	request(http.StatusOK)
	principal.Policy.Rules = []adminaccess.Rule{write}
	request(http.StatusNotFound)
	principal.Policy.Rules = []adminaccess.Rule{read, write}
	request(http.StatusOK)
	account.GroupIDs = []string{"other"}
	request(http.StatusNotFound)
	account.GroupIDs = []string{"selected"}
	account.Platform = "anthropic"
	request(http.StatusNotFound)
	account.Platform = "openai"
	account.Type = "apikey"
	request(http.StatusNotFound)
	account.Type = "oauth"
	account.ParentAccountID = &parentID
	request(http.StatusNotFound)
	parent.GroupIDs = []string{"selected"}
	request(http.StatusOK)
	// The dedicated grant never adds login fields to account DTOs.
	projected := scopedAdminAccountDTO(account, principal.Policy)
	require.NotContains(t, projected["credentials"], "login_username")
	require.NotContains(t, projected["credentials"], "login_password")
	require.NotContains(t, projected["credentials"], "login_totp_secret")
}
