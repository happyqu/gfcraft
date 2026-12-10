package controller

import (
	"context"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	adminAuth "github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
)

type AuthController struct{}

func NewAuth() *AuthController {
	return &AuthController{}
}

// Login 管理员登录
func (c *AuthController) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	return adminAuth.Login(ctx, req)
}

// Logout 管理员登出
func (c *AuthController) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	return adminAuth.Logout(ctx, req)
}
