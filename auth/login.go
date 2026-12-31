package auth

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	adminAuth "github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
)

// LoginAccount 提供账号身份、联系方式及密码验证，不暴露原始密码哈希。
type LoginAccount = adminAuth.LoginAccount

// LoginResult 与框架默认登录成功响应保持一致。
type LoginResult = v1.LoginRes

// FindLoginAccount 查询启用的后台账号；查到账号不等于已通过认证。
func FindLoginAccount(ctx context.Context, username string) (*LoginAccount, error) {
	return adminAuth.FindLoginAccount(ctx, username)
}

// FindLoginAccountByID 仅用于服务端已绑定账号的认证流程，例如二次验证或 SSO。
func FindLoginAccountByID(ctx context.Context, userID int) (*LoginAccount, error) {
	return adminAuth.FindLoginAccountByID(ctx, userID)
}

func CheckLoginRate(r *ghttp.Request, username string) error {
	return adminAuth.CheckLoginRate(r, username)
}

func CheckLoginIP(r *ghttp.Request) error {
	return adminAuth.CheckLoginIP(r)
}

// CompleteLogin 在所有业务认证因子及安全策略通过后调用。
// 它签发由 Redis 管理的后台 Token，并返回用户信息与权限，不依赖 Cookie。
// 它不会自动验证密码、验证码或调用 IP / 限流策略。
func CompleteLogin(r *ghttp.Request, account *LoginAccount) (*LoginResult, error) {
	return adminAuth.CompleteLogin(r, account)
}

// RecordLoginAttempt 记录最终登录成功或失败，禁止将敏感凭据放入 err。
func RecordLoginAttempt(r *ghttp.Request, username string, account *LoginAccount, startedAt time.Time, err error) {
	adminAuth.RecordLoginAttempt(r, username, account, startedAt, err)
}
