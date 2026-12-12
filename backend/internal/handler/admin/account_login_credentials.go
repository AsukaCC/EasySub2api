package admin

import (
	"context"
	"strings"

	"github.com/AsukaCC/EasySub2api/internal/domain"
	"github.com/AsukaCC/EasySub2api/internal/pkg/response"
	"github.com/AsukaCC/EasySub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type loginImportError struct {
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type loginImportResult struct {
	Created int                `json:"created"`
	Errors  []loginImportError `json:"errors"`
}

func (h *AccountHandler) ImportLoginCredentials(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var req struct {
		Platform string `json:"platform"`
		Text     string `json:"text"`
	}
	if c.ShouldBindJSON(&req) != nil || !domain.IsAccountPlatform(req.Platform) || len(req.Text) > 2<<20 {
		response.BadRequest(c, "Invalid account import")
		return
	}
	type row struct {
		line   int
		record service.AccountLoginRecord
	}
	var rows []row
	seen := make(map[string]bool)
	result := loginImportResult{Errors: []loginImportError{}}
	line := 0
	for raw := range strings.SplitSeq(req.Text, "\n") {
		line++
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if len(rows)+len(result.Errors) >= 100 {
			response.BadRequest(c, "Too many accounts")
			return
		}
		const separator = "----"
		username, rest, _ := strings.Cut(raw, separator)
		username = strings.TrimSpace(username)
		// Split at the last separator so a password may itself contain hyphens.
		end := strings.LastIndex(rest, separator)
		if username == "" || end <= 0 {
			result.Errors = append(result.Errors, loginImportError{line, "format"})
			continue
		}
		password := rest[:end]
		secret := strings.TrimSpace(rest[end+len(separator):])
		if strings.TrimSpace(password) == "" || secret == "" {
			result.Errors = append(result.Errors, loginImportError{line, "format"})
			continue
		}
		record := service.AccountLoginRecord{Username: username, Password: password, TOTP: secret}
		if _, err := record.Credentials(); err != nil {
			result.Errors = append(result.Errors, loginImportError{line, "invalid"})
			continue
		}
		if seen[username] {
			result.Errors = append(result.Errors, loginImportError{line, "duplicate"})
			continue
		}
		seen[username] = true
		rows = append(rows, row{line, record})
	}
	if len(result.Errors) > 0 {
		response.Success(c, result)
		return
	}
	if len(rows) == 0 {
		response.BadRequest(c, "No accounts provided")
		return
	}
	executeAdminIdempotentJSON(c, "admin.accounts.import_login_credentials", req, service.DefaultWriteIdempotencyTTL(), func(ctx context.Context) (any, error) {
		for _, item := range rows {
			_, err := h.adminService.CreateAccount(ctx, &service.CreateAccountInput{Platform: req.Platform, LoginRecord: &item.record})
			if err != nil {
				result.Errors = append(result.Errors, loginImportError{item.line, "save"})
				continue
			}
			result.Created++
		}
		return result, nil
	})
}

// GetLoginCredentials is an admin-only, audited read, separate from account lists.
func (h *AccountHandler) GetLoginCredentials(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	accountID, err := parseEntityID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	account, err := h.adminService.GetAccount(c.Request.Context(), accountID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	result := make(map[string]string, 3)
	for _, key := range []string{service.AccountLoginUsernameKey, service.AccountLoginPasswordKey, service.AccountLoginTOTPKey} {
		result[key] = account.GetCredential(key)
	}
	response.Success(c, result)
}
