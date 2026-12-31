package middleware

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/logservice"

	"github.com/happyqu/gfcraft/internal/module/system/service/admin/credential"
	adminOperationLog "github.com/happyqu/gfcraft/internal/module/system/service/admin/operationlog"
)

// OperationLog records backend admin mutations after the handler finishes.
func OperationLog(module, action string) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		startedAt := time.Now()
		r.Middleware.Next()

		if !shouldWriteOperationLog(action) {
			return
		}

		err := r.GetError()
		status := 1
		errorMsg := ""
		if err != nil {
			status = 0
			// 不将可能包含用户输入的原始错误写入操作审计表。
			errorMsg = "请求执行失败"
		}

		identity := credential.FromContext(r.Context())
		input := &adminOperationLog.CreateInput{
			UserId:       identity.UserID,
			Username:     identity.Username,
			Module:       module,
			Action:       action,
			ResourceType: resourceType(module),
			ResourceId:   resourceId(r),
			Description:  operationDescription(module, action, r.URL.Path),
			RequestData:  requestData(r),
			IpAddress:    config.ClientIP(r),
			UserAgent:    r.UserAgent(),
			Status:       status,
			ErrorMsg:     errorMsg,
			Duration:     int(time.Since(startedAt).Milliseconds()),
		}

		if logErr := adminOperationLog.Create(r.Context(), input); logErr != nil {
			logservice.Default().Error(r.Context(), logErr)
		}
	}
}

func shouldWriteOperationLog(action string) bool {
	switch action {
	case "query":
		return false
	default:
		return true
	}
}

func resourceType(module string) string {
	return strings.ReplaceAll(module, ":", "_")
}

func resourceId(r *ghttp.Request) string {
	if id := r.Get("id").String(); id != "" {
		return id
	}
	if id := r.GetRouter("id").String(); id != "" {
		return id
	}
	if ids := r.Get("ids").Strings(); len(ids) > 0 {
		return strings.Join(ids, ",")
	}
	return ""
}

const maxAuditRequestBytes = 16 * 1024

func requestData(r *ghttp.Request) string {
	data := r.GetRequestMap()
	if len(data) == 0 {
		return ""
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return ""
	}
	return sanitizeAuditJSON(raw)
}

// 不记录无法解析或过大的原始内容；统一递归清洗嵌套请求。
func sanitizeAuditJSON(raw []byte) string {
	if len(raw) > maxAuditRequestBytes {
		return `{"omitted":"request too large"}`
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	redactAuditValue(value)
	cleaned, err := json.Marshal(value)
	if err != nil || len(cleaned) > maxAuditRequestBytes {
		return `{"omitted":"request too large"}`
	}
	return string(cleaned)
}

var normalizeKey = strings.NewReplacer("_", "", "-", "", ".", "", " ", "", "[", "", "]", "")

// redactAuditValue 只处理日志副本，不修改业务请求中的字段。
func redactAuditValue(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			normalized := normalizeKey.Replace(strings.ToLower(key))
			for _, name := range []string{"password", "passwd", "pwd", "token", "secret", "apikey", "apiv2key", "apiv3key", "authorization", "privatekey", "credential", "sessionid", "accesskey", "signkey", "cookie", "passphrase", "verificationcode", "captcha", "otp"} {
				if strings.Contains(normalized, name) {
					v[key] = "[REDACTED]"
					break
				}
			}
			redactAuditValue(item)
		}
	case []any:
		for _, item := range v {
			redactAuditValue(item)
		}
	}
}

func operationDescription(module, action, path string) string {
	actionText := map[string]string{
		"create": "新增",
		"update": "修改",
		"delete": "删除",
	}
	if text, ok := actionText[action]; ok {
		action = text
	}
	return strings.TrimSpace(action + " " + module + " " + path)
}
