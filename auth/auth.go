// Package auth 提供业务后台路由可复用的系统认证与鉴权能力。
package auth

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
)

func LoginRequired(r *ghttp.Request) { middleware.LoginRequired(r) }

func AdminUserID(ctx context.Context) int { return middleware.AuthenticatedAdminUserID(ctx) }

func AdminSubject(ctx context.Context) string { return middleware.AuthenticatedAdminSubject(ctx) }

func Permission(permission string) ghttp.HandlerFunc { return middleware.Permission(permission) }

func PermissionAny(permissions ...string) ghttp.HandlerFunc { return middleware.PermissionAny(permissions...) }

func OperationLog(module, action string) ghttp.HandlerFunc { return middleware.OperationLog(module, action) }
