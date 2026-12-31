// Package credential 管理后台不依赖 Cookie 的 Redis 登录凭据。
package credential

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/happyqu/gfcraft/cache"
	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

var ErrInvalid = errors.New("invalid or expired admin credential")

const tokenBytes = 32

type Identity struct {
	UserID          int    `json:"user_id"`
	Username        string `json:"username"`
	PasswordVersion string `json:"password_version"`
}

type identityKey struct{}

// WithIdentity 仅在服务端鉴权通过后设置，请求中的用户 ID 不可信。
func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, identity)
}

func FromContext(ctx context.Context) Identity {
	identity, _ := ctx.Value(identityKey{}).(Identity)
	return identity
}

func tokenKey(token string) (string, error) {
	if len(token) != tokenBytes*2 {
		return "", ErrInvalid
	}
	if _, err := hex.DecodeString(token); err != nil {
		return "", ErrInvalid
	}
	// Redis 键和缓存错误信息均不保存客户端原始 Token。
	return hashutil.SHA256(token), nil
}

func options(ctx context.Context) ([]cache.Option, error) {
	group, err := config.SessionRedisGroup(ctx)
	if err != nil {
		return nil, err
	}
	// 隔离旧版固定过期的凭据，升级后须重新登录，避免旧的 24 小时 TTL 绕过新策略。
	return []cache.Option{cache.Group(group), cache.Prefix("admin-token-v2")}, nil
}

func Issue(ctx context.Context, identity Identity) (string, error) {
	if identity.UserID <= 0 || identity.PasswordVersion == "" {
		return "", ErrInvalid
	}
	ttl, err := config.AdminTokenLifetime(ctx)
	if err != nil {
		return "", err
	}
	opts, err := options(ctx)
	if err != nil {
		return "", err
	}
	var raw [tokenBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw[:])
	key, err := tokenKey(token)
	if err != nil {
		return "", err
	}
	added, err := cache.Add(ctx, key, identity, ttl, opts...)
	if err != nil {
		return "", err
	}
	if !added {
		return "", errors.New("admin credential collision")
	}
	return token, nil
}

func Lookup(ctx context.Context, token string) (Identity, error) {
	key, err := tokenKey(token)
	if err != nil {
		return Identity{}, err
	}
	opts, err := options(ctx)
	if err != nil {
		return Identity{}, err
	}
	ttl, err := config.AdminTokenLifetime(ctx)
	if err != nil {
		return Identity{}, err
	}
	// 限频续期与读取原子完成，短有效期按比例缩短续期间隔。
	identity, err := cache.GetAndRenew[Identity](ctx, key, ttl, min(5*time.Minute, ttl/24), opts...)
	if errors.Is(err, cache.ErrMiss) {
		return Identity{}, ErrInvalid
	}
	if err != nil {
		return Identity{}, err
	}
	if identity.UserID <= 0 || identity.PasswordVersion == "" {
		return Identity{}, ErrInvalid
	}
	return identity, nil
}

// Revoke 原子删除当前 Token，并返回其服务端身份供注销日志使用。
func Revoke(ctx context.Context, token string) (Identity, error) {
	key, err := tokenKey(token)
	if errors.Is(err, ErrInvalid) {
		return Identity{}, nil
	}
	if err != nil {
		return Identity{}, err
	}
	opts, err := options(ctx)
	if err != nil {
		return Identity{}, err
	}
	identity, err := cache.Pull[Identity](ctx, key, opts...)
	if errors.Is(err, cache.ErrMiss) {
		return Identity{}, nil
	}
	return identity, err
}
