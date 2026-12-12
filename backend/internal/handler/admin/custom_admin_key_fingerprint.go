package admin

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AsukaCC/EasySub2api/internal/pkg/adminaccess"
	"github.com/AsukaCC/EasySub2api/internal/pkg/response"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// Scoped responses omit audit identities and group associations. A key ID is
// useful for editing only when it belongs to the admin who issued this key.
func scopedFingerprintSnapshot(snapshot *service.ModelFingerprintSnapshot, actor string) *service.ModelFingerprintSnapshot {
	if snapshot == nil {
		return nil
	}
	out := *snapshot
	if out.UserID != actor {
		out.APIKeyID = ""
	}
	out.UserID, out.GroupID = "", nil
	return &out
}

func (h *AccountHandler) scopedAdminFingerprint(c *gin.Context) bool {
	const base = "/api/v1/admin/accounts/:id/model-fingerprint"
	if !strings.HasPrefix(c.FullPath(), base) {
		return false
	}
	path := strings.TrimPrefix(c.FullPath(), base)
	action := "accounts.fingerprint.read"
	switch {
	case c.Request.Method == http.MethodGet && (path == "" || path == "/history" || path == "/schedule"):
	case c.Request.Method == http.MethodGet && (path == "/models" || path == "/api-keys"),
		c.Request.Method == http.MethodPut && path == "/schedule":
		action = "accounts.fingerprint.write"
	default:
		response.Error(c, http.StatusForbidden, "未开放此归因操作")
		return true
	}
	ctx := c.Request.Context()
	principal := adminaccess.RestrictedFromContext(ctx)
	if principal == nil || principal.CreatorID == "" {
		response.Error(c, http.StatusForbidden, "缺少受限身份")
		return true
	}
	id, err := parseEntityID(c.Param("id"))
	if err != nil || id == "" {
		response.BadRequest(c, "账户 ID 无效")
		return true
	}
	account, ok := scopedAuthorizedAccount(c, h.adminService, id, action, true)
	if !ok {
		return true
	}
	actor := principal.CreatorID
	c.Header("Cache-Control", "no-store")
	if path == "" {
		snapshot, err := service.ParseModelFingerprintSnapshot(account.Extra[service.ModelFingerprintExtraKey], time.Now())
		if err != nil {
			scopedAdminAccountError(c, err)
		} else {
			response.Success(c, scopedFingerprintSnapshot(snapshot, actor))
		}
		return true
	}
	svc := h.accountTestService
	if svc == nil {
		response.Error(c, http.StatusServiceUnavailable, "归因服务不可用")
		return true
	}
	var result any
	switch path {
	case "/api-keys":
		result, err = svc.ListFingerprintKeys(ctx, id, actor, c.Query("search"))
	case "/models":
		result, err = svc.GetFingerprintModelsForKey(ctx, id, actor, c.Query("api_key_id"))
	case "/history":
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		var history *service.ModelFingerprintHistory
		history, err = svc.GetFingerprintHistory(ctx, id, page, size)
		if err == nil {
			for i, item := range history.Items {
				history.Items[i] = scopedFingerprintSnapshot(item, actor)
			}
			result = history
		}
	case "/schedule":
		if c.Request.Method == http.MethodGet {
			var schedule *service.ModelFingerprintSchedule
			schedule, err = svc.GetFingerprintSchedule(ctx, id)
			if err == nil {
				if schedule.UserID != actor {
					schedule.Options.APIKeyID = ""
				}
				result = schedule
			}
			break
		}
		api, ok := h.adminService.(service.ScopedAdminAccounts)
		if !ok {
			response.Error(c, http.StatusServiceUnavailable, "受限账户服务不可用")
			return true
		}
		var plan service.ModelFingerprintSchedule
		if c.ShouldBindJSON(&plan) != nil {
			response.BadRequest(c, "定时配置格式无效")
			return true
		}
		plan.AccountID, plan.UserID = id, actor
		_, err = api.ScopedAdminWrite(ctx, id, action, nil, func(txctx context.Context, current *service.Account) (*service.Account, error) {
			return current, svc.SetFingerprintSchedule(txctx, &plan)
		})
		result = plan
	}
	if err != nil {
		scopedAdminAccountError(c, err)
	} else {
		response.Success(c, result)
	}
	return true
}
