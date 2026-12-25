package middleware

import (
	"context"
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

type adminSubjectContextKey struct{}
type adminUserIDContextKey struct{}

// AuthenticatedAdminSubject 返回后台鉴权中间件确认的当前账号主体。
func AuthenticatedAdminSubject(ctx context.Context) string {
	subject, _ := ctx.Value(adminSubjectContextKey{}).(string)
	return subject
}

// AuthenticatedAdminUserID 返回后台鉴权中间件确认的当前账号ID。
func AuthenticatedAdminUserID(ctx context.Context) int {
	userID, _ := ctx.Value(adminUserIDContextKey{}).(int)
	return userID
}

type SubjectResolver func(r *ghttp.Request) (string, bool)

// LoginRequired 校验登录凭据和账号有效状态。
func LoginRequired(r *ghttp.Request) {
	if _, ok := adminSubject(r); !ok {
		return
	}
	r.Middleware.Next()
}

// Permission 校验登录状态后检查后台权限码。
func Permission(permission string) ghttp.HandlerFunc {
	return Require(coreCasbin.AdminScope().Perm(permission), adminSubject)
}

// PermissionAny 允许新增和编辑表单共用附件等操作。
// 登录或权限检查发生错误时拒绝继续执行。
func PermissionAny(permissions ...string) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		subject, ok := adminSubject(r)
		if !ok {
			return
		}
		for _, permission := range permissions {
			allowed, err := coreCasbin.Can(r.Context(), subject, coreCasbin.AdminScope().Perm(permission))
			if err != nil {
				handler.WriteError(r, exception.Error("权限检查失败"))
				return
			}
			if allowed {
				r.Middleware.Next()
				return
			}
		}
		handler.WriteError(r, exception.Error("无权限访问", 403))
	}
}

// Require 解析指定业务的主体并检查权限码。
func Require(permission string, resolveSubject SubjectResolver) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		subject, ok := resolveSubject(r)
		if !ok {
			return
		}

		hasPermission, err := coreCasbin.Can(r.Context(), subject, permission)
		if err != nil {
			handler.WriteError(r, exception.Error("权限检查失败"))
			return
		}

		if !hasPermission {
			handler.WriteError(r, exception.Error("无权限访问", 403))
			return
		}

		r.Middleware.Next()
	}
}

func adminSubject(r *ghttp.Request) (string, bool) {
	// A preceding login or permission middleware may already have verified
	// this request. Reuse only the authenticated request context; subsequent
	// HTTP requests still check the session, account status and password version.
	if subject := AuthenticatedAdminSubject(r.Context()); subject != "" {
		return subject, true
	}
	userId, ok := currentUserId(r)
	if !ok {
		return "", false
	}
	subject := coreCasbin.AdminSubject(userId)
	ctx := context.WithValue(r.Context(), adminSubjectContextKey{}, subject)
	ctx = context.WithValue(ctx, adminUserIDContextKey{}, userId)
	r.SetCtx(ctx)
	return subject, true
}

func currentUserId(r *ghttp.Request) (int, bool) {
	token := r.Header.Get("X-Token")
	if token == "" {
		handler.WriteError(r, exception.Error("未登录", 401))
		return 0, false
	}

	session, err := r.Session.Data()
	if err != nil {
		handler.WriteError(r, exception.Error("登录会话不可用，请稍后重试", 503))
		return 0, false
	}
	sessionToken := gconv.String(session["token"])
	if sessionToken == "" || sessionToken != token {
		handler.WriteError(r, exception.Error("登录已过期", 401))
		return 0, false
	}

	userIdStr := gconv.String(session["userId"])
	if userIdStr == "" {
		handler.WriteError(r, exception.Error("未登录", 401))
		return 0, false
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil || userId <= 0 {
		handler.WriteError(r, exception.Error("用户ID无效", 401))
		return 0, false
	}

	// 每次请求检查账号状态，使禁用和删除立即阻断已有会话。
	var user *entity.SysUser
	err = dao.SysUser.Ctx(r.Context()).Fields("id", "password", "password_changed_at", "created_at").Where("id", userId).Where("status", 1).Where("is_frozen", 0).Scan(&user)
	if err != nil {
		// 数据库故障属于内部错误：用 Wrap 保留原因，响应侧统一显示"系统错误"，不向前端透出细节。
		handler.WriteError(r, exception.Wrap(err, "账号状态检查失败"))
		return 0, false
	}
	if user == nil || gconv.String(session["passwordVersion"]) != hashutil.SHA256(user.Password) {
		r.Session.Remove("token")
		r.Session.Remove("userId")
		r.Session.Remove("passwordVersion")
		handler.WriteError(r, exception.Error("账号状态或密码已变化，请重新登录", 401))
		return 0, false
	}
	required, err := password.ChangeRequired(r.Context(), user)
	if err != nil {
		handler.WriteError(r, err)
		return 0, false
	}
	if required {
		handler.WriteError(r, exception.Error("请重新登录并修改密码", 401))
		return 0, false
	}
	return userId, true
}
