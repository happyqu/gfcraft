// Package auth 提供业务后台路由可复用的系统认证与鉴权能力。
package auth

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	adminAuth "github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
	"github.com/happyqu/gfcraft/internal/module/system/admin/middleware"
)

// LoginFunc 一次完整的登录处理。直接接收原始请求，
// 业务端可自由读取任意字段、自行决定如何写响应，无需定义请求结构体。
type LoginFunc = adminAuth.LoginFunc

// SetLoginHandler 替换后台登录流程。
//
// 必须在 gfcraft.Run 之前调用；默认实现是用户名 + 密码登录。
// 替换后请求体不再受内置协议约束，可自行实现邮箱验证码、LDAP、SSO 等。
//
//	auth.SetLoginHandler(func(r *ghttp.Request) {
//		// 自行读取任意字段、校验、写 Session
//	})
//
// 需保持 Session 中的 token / userId / passwordVersion 三个键，
// 框架的登录中间件依赖它们；未通过二次验证前不写入即可自动拦截后续请求。
func SetLoginHandler(handler LoginFunc) {
	adminAuth.LoginHandler = handler
}

// LoginHandler 返回当前登录处理函数，便于业务端在自定义实现中复用默认流程。
func LoginHandler() LoginFunc {
	return adminAuth.LoginHandler
}

func LoginRequired(r *ghttp.Request) { middleware.LoginRequired(r) }

func AdminUserID(ctx context.Context) int { return middleware.AuthenticatedAdminUserID(ctx) }

func AdminSubject(ctx context.Context) string { return middleware.AuthenticatedAdminSubject(ctx) }

func Permission(permission string) ghttp.HandlerFunc { return middleware.Permission(permission) }

func PermissionAny(permissions ...string) ghttp.HandlerFunc {
	return middleware.PermissionAny(permissions...)
}

func OperationLog(module, action string) ghttp.HandlerFunc {
	return middleware.OperationLog(module, action)
}
