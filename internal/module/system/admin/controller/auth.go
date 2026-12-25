package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	adminAuth "github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
)

type AuthController struct{}

func NewAuth() *AuthController {
	return &AuthController{}
}

// Login 管理员登录。直接交给 adminAuth.LoginHandler，业务端可整体替换，
// 请求体格式不受限制。
func (c *AuthController) Login(r *ghttp.Request) {
	adminAuth.LoginHandler(r)
}

// Logout 管理员登出
func (c *AuthController) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	return adminAuth.Logout(ctx, req)
}

func (c *AuthController) RecoverPassword(ctx context.Context, req *v1.RecoverPasswordReq) (*v1.RecoverPasswordRes, error) {
	return adminAuth.RecoverPassword(ctx, req)
}
