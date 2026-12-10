package access

import (
	"context"
	"strings"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
	rbac "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
)

type fieldAuthorizationKey struct{}

type fieldAuthorizer struct {
	can        func(string) bool
	hasAnyRole func([]string) bool
}

// WithFieldAuthorization 把当前后台用户的权限和角色判定放入请求上下文。
func WithFieldAuthorization(ctx context.Context) context.Context {
	if ctx.Value(fieldAuthorizationKey{}) != nil {
		return ctx
	}
	subject := middleware.AuthenticatedAdminSubject(ctx)
	checked := map[string]bool{}
	check := func(permission string) bool {
		if allowed, ok := checked[permission]; ok {
			return allowed
		}
		allowed := false
		if subject != "" {
			ok, err := rbac.AdminScope().Can(ctx, subject, permission)
			allowed = err == nil && ok
		}
		checked[permission] = allowed
		return allowed
	}
	var roles map[string]bool
	hasAnyRole := func(codes []string) bool {
		if subject == "" {
			return false
		}
		if roles == nil {
			roles = map[string]bool{}
			granted, err := rbac.Roles(ctx, subject)
			if err == nil {
				for _, role := range granted {
					roles[role] = true
				}
			}
		}
		for _, code := range codes {
			if roles[rbac.AdminScope().Role(code)] {
				return true
			}
		}
		return false
	}
	return context.WithValue(ctx, fieldAuthorizationKey{}, fieldAuthorizer{can: check, hasAnyRole: hasAnyRole})
}

// FieldPermissionAllowed 判断权限码是否通过当前后台用户的权限校验。
func FieldPermissionAllowed(ctx context.Context, permission string) bool {
	if permission == "" {
		return true
	}
	if ctx == nil {
		return false
	}
	auth, _ := ctx.Value(fieldAuthorizationKey{}).(fieldAuthorizer)
	return auth.can != nil && auth.can(permission)
}

// PageUpdateAllowed 使用页面的更新权限校验编辑回显和行内选项。
func PageUpdateAllowed(ctx context.Context, page pageconfig.Page) bool {
	return FieldPermissionAllowed(ctx, page.Permission()+":update")
}

// FieldAccessAllowed 判断显式权限码或角色规则是否通过。
func FieldAccessAllowed(ctx context.Context, rule pageconfig.FieldAccess) bool {
	if ctx == nil {
		return false
	}
	if permission := strings.TrimSpace(rule.Permission); permission != "" && FieldPermissionAllowed(ctx, permission) {
		return true
	}
	auth, _ := ctx.Value(fieldAuthorizationKey{}).(fieldAuthorizer)
	return len(rule.Roles) > 0 && auth.hasAnyRole != nil && auth.hasAnyRole(rule.Roles)
}

// FieldForbidden 返回统一的字段无权访问错误。
func FieldForbidden() error {
	return exception.Error("无权访问该字段", 403)
}
