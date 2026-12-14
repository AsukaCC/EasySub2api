package service

import (
	"log/slog"

	infraerrors "github.com/AsukaCC/EasySub2api/internal/pkg/errors"
	"github.com/gin-gonic/gin"
)

const requestIntegrityModeKey = "request_integrity_mode"

func (a *Account) RequestIntegrityMode() string {
	if a == nil || a.Platform != PlatformOpenAI {
		return "off"
	}
	if mode, ok := a.Extra[requestIntegrityModeKey].(string); ok {
		switch mode {
		case "off", "observe", "enforce":
			return mode
		}
	}
	return "off"
}

func validateRequestIntegrityExtra(extra map[string]any) error {
	value, present := extra[requestIntegrityModeKey]
	if !present || value == nil {
		return nil
	}
	if mode, ok := value.(string); ok && (mode == "off" || mode == "observe" || mode == "enforce") {
		return nil
	}
	return infraerrors.BadRequest("REQUEST_INTEGRITY_INVALID", "请求完整性模式必须为关闭、仅观察或严格拦截")
}

func checkAccountRequestIntegrity(c *gin.Context, a *Account, original, forwarded []byte) error {
	mode := a.RequestIntegrityMode()
	if mode == "off" {
		return nil
	}
	err := validateMode1RequestIntegrityForAccount(a, original, forwarded)
	if err == nil {
		return nil
	}
	if c != nil {
		c.Set("request_integrity_difference", true)
	}
	// Error text is produced by the validator and contains field names only;
	// never record request bodies, credentials or conversation content here.
	detail := infraerrors.FromError(err)
	slog.Warn("account_request_integrity_difference", "account_id", a.ID, "mode", mode,
		"reason", detail.Reason, "field", detail.Metadata["field"], "change", detail.Metadata["change"], "error", detail.Message)
	if mode == "enforce" {
		return err
	}
	return nil
}
