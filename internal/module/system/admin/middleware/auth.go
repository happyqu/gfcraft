package middleware

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/credential"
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
	identity, ok := currentIdentity(r)
	if !ok {
		return "", false
	}
	subject := coreCasbin.AdminSubject(identity.UserID)
	ctx := credential.WithIdentity(r.Context(), identity)
	ctx = context.WithValue(ctx, adminSubjectContextKey{}, subject)
	ctx = context.WithValue(ctx, adminUserIDContextKey{}, identity.UserID)
	r.SetCtx(ctx)
	return subject, true
}

func currentIdentity(r *ghttp.Request) (credential.Identity, bool) {
	token := r.Header.Get("X-Token")
	identity, err := credential.Lookup(r.Context(), token)
	if errors.Is(err, credential.ErrInvalid) {
		handler.WriteError(r, exception.Error("登录已过期，请重新登录", 401))
		return credential.Identity{}, false
	}
	if err != nil {
		handler.WriteError(r, exception.Error("登录会话不可用，请稍后重试", 503))
		return credential.Identity{}, false
	}

	// 每次请求检查账号状态，使禁用和删除立即阻断已有凭据。
	var user *entity.SysUser
	err = dao.SysUser.Ctx(r.Context()).Fields("id", "password", "password_changed_at", "created_at").Where("id", identity.UserID).Where("status", 1).Where("is_frozen", 0).Scan(&user)
	if err != nil {
		handler.WriteError(r, exception.Wrap(err, "账号状态检查失败"))
		return credential.Identity{}, false
	}
	if user == nil || identity.PasswordVersion != hashutil.SHA256(user.Password) {
		_, _ = credential.Revoke(r.Context(), token)
		handler.WriteError(r, exception.Error("账号状态或密码已变化，请重新登录", 401))
		return credential.Identity{}, false
	}
	required, err := password.ChangeRequired(r.Context(), user)
	if err != nil {
		handler.WriteError(r, err)
		return credential.Identity{}, false
	}
	if required {
		handler.WriteError(r, exception.Error("请重新登录并修改密码", 401))
		return credential.Identity{}, false
	}
	return identity, true
}
