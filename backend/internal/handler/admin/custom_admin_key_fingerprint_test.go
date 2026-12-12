//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/pkg/adminaccess"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type scopedFingerprintAdminStub struct {
	service.AdminService
	service.ScopedAdminAccounts
	account *service.Account
	action  string
}

func (s *scopedFingerprintAdminStub) GetAccount(context.Context, string) (*service.Account, error) {
	return s.account, nil
}
func (s *scopedFingerprintAdminStub) ScopedAdminWrite(ctx context.Context, id, action string, _ map[string]json.RawMessage, run func(context.Context, *service.Account) (*service.Account, error)) (*service.Account, error) {
	s.action = action
	return run(ctx, s.account)
}

type scopedFingerprintRepoStub struct {
	service.AccountRepository
	account *service.Account
	saved   *service.ModelFingerprintSchedule
}

func (s *scopedFingerprintRepoStub) GetByID(context.Context, string) (*service.Account, error) {
	return s.account, nil
}
func (s *scopedFingerprintRepoStub) GetModelFingerprintSchedule(context.Context, string) (*service.ModelFingerprintSchedule, error) {
	return &service.ModelFingerprintSchedule{UserID: "other-admin", Options: service.ModelFingerprintOptions{APIKeyID: "other-key", Model: "model-one"}}, nil
}
func (s *scopedFingerprintRepoStub) SetModelFingerprintSchedule(_ context.Context, plan *service.ModelFingerprintSchedule) error {
	s.saved = plan
	return nil
}
func (s *scopedFingerprintRepoStub) ListModelFingerprintHistory(context.Context, string, int, int) (*service.ModelFingerprintHistory, error) {
	return &service.ModelFingerprintHistory{Items: []*service.ModelFingerprintSnapshot{s.account.Extra[service.ModelFingerprintExtraKey].(*service.ModelFingerprintSnapshot)}}, nil
}
func (s *scopedFingerprintRepoStub) ListDueModelFingerprints(context.Context, time.Time) ([]service.ModelFingerprintSchedule, error) {
	panic("unexpected scheduler call")
}
func (s *scopedFingerprintRepoStub) CleanupModelFingerprintHistory(context.Context, time.Time) error {
	panic("unexpected cleanup")
}

func TestScopedAdminFingerprintScopeAndProjection(t *testing.T) {
	const id = "01995000-0000-7000-8000-000000000001"
	const path = "/api/v1/admin/accounts/:id/model-fingerprint"
	group := "private-group"
	snapshot := &service.ModelFingerprintSnapshot{UserID: "other-admin", APIKeyID: "other-key", GroupID: &group, Model: "model-one", Status: "completed", StartedAt: time.Now()}
	account := &service.Account{ID: id, Type: "oauth", Platform: "openai", GroupIDs: []string{"selected"}, Extra: map[string]any{service.ModelFingerprintExtraKey: snapshot}}
	admin := &scopedFingerprintAdminStub{account: account}
	repo := &scopedFingerprintRepoStub{account: account}
	h := &AccountHandler{adminService: admin, accountTestService: service.NewAccountTestService(repo, nil, nil, nil, nil, nil, nil, nil)}
	principal := &adminaccess.Principal{CreatorID: "creator", Policy: adminaccess.Policy{Rules: []adminaccess.Rule{
		{Permissions: []string{"accounts.fingerprint.read"}, GroupIDs: []string{"selected"}, AccountTypes: []string{"oauth"}},
		{Permissions: []string{"accounts.fingerprint.write"}, GroupIDs: []string{"different"}, AccountTypes: []string{"oauth"}},
	}}}
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
	}, h.ScopedAdminKeyAccounts)
	fallback := func(c *gin.Context) { t.Fatal("restricted request reached full admin handler") }
	for _, suffix := range []string{"", "/history", "/schedule", "/models", "/api-keys"} {
		r.GET(path+suffix, fallback)
	}
	r.PUT(path+"/schedule", fallback)
	request := func(method, suffix string, code int) string {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(method, strings.Replace(path, ":id", id, 1)+suffix, strings.NewReader(`{"enabled":false,"account_id":"ignored","user_id":"ignored"}`)))
		require.Equal(t, code, rec.Code, rec.Body.String())
		return rec.Body.String()
	}
	for _, suffix := range []string{"", "/history", "/schedule"} {
		body := request(http.MethodGet, suffix, 200)
		require.Contains(t, body, "model-one")
		for _, secret := range []string{"other-key", "other-admin", group} {
			require.NotContains(t, body, secret)
		}
	}
	require.Equal(t, "other-key", snapshot.APIKeyID)
	request(http.MethodGet, "/models", 404)
	request(http.MethodGet, "/api-keys", 404)
	request(http.MethodPut, "/schedule", 404)
	require.Nil(t, repo.saved)
	account.GroupIDs = []string{"different"}
	request(http.MethodGet, "/history", 404)
	request(http.MethodPut, "/schedule", 200)
	require.Equal(t, "accounts.fingerprint.write", admin.action)
	require.NotNil(t, repo.saved)
	require.Equal(t, id, repo.saved.AccountID)
	require.Equal(t, principal.CreatorID, repo.saved.UserID)
}
