//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AsukaCC/EasySub2api/internal/handler/dto"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type loginCredentialsAdminStub struct {
	service.AdminService
	account *service.Account
	created []*service.CreateAccountInput
}

func (s *loginCredentialsAdminStub) CreateAccount(_ context.Context, in *service.CreateAccountInput) (*service.Account, error) {
	s.created = append(s.created, in)
	if in.LoginRecord.Username == "fail" {
		return nil, errors.New("internal failure containing " + in.LoginRecord.Password)
	}
	return &service.Account{}, nil
}

func TestAccountLoginImport(t *testing.T) {
	stub := &loginCredentialsAdminStub{}
	h := &AccountHandler{adminService: stub}
	router := gin.New()
	router.POST("/import", h.ImportLoginCredentials)
	post := func(platform, text string, status int) gjson.Result {
		body, err := json.Marshal(gin.H{"platform": platform, "text": text})
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/import", strings.NewReader(string(body))))
		require.Equal(t, status, rec.Code)
		require.NotContains(t, rec.Body.String(), "private")
		require.NotContains(t, rec.Body.String(), "JBSWY3DPEHPK3PXP")
		return gjson.GetBytes(rec.Body.Bytes(), "data")
	}
	const good = " demo ---- private---word ----JBSWY3DPEHPK3PXP\r\n"
	post("composite", good, 400)
	post("openai", strings.Repeat(good, 101), 400)
	result := post("openai", good+"\nwrong---private----MY\nmissing----private----\ninvalid----private----!!\nlegacy----private---MY\n"+good, 200)
	require.Empty(t, stub.created)
	require.Equal(t, `[3,4,5,6,7]`, result.Get("errors.#.line").Raw)
	require.Equal(t, `["format","format","invalid","format","duplicate"]`, result.Get("errors.#.reason").Raw)
	result = post("openai", good+"\nfail----private----MY", 200)
	require.Len(t, stub.created, 2)
	require.Equal(t, "openai", stub.created[0].Platform)
	require.Equal(t, " private---word ", stub.created[0].LoginRecord.Password)
	require.Equal(t, "JBSWY3DPEHPK3PXP", stub.created[0].LoginRecord.TOTP)
	require.Equal(t, "private", stub.created[1].LoginRecord.Password)
	require.Equal(t, "demo", stub.created[0].LoginRecord.Username)
	require.Equal(t, int64(1), result.Get("created").Int())
	require.Equal(t, int64(3), result.Get("errors.0.line").Int())
	require.Equal(t, "save", result.Get("errors.0.reason").String())
}

func (s *loginCredentialsAdminStub) GetAccount(context.Context, string) (*service.Account, error) {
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
