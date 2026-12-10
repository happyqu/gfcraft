package auth

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/cache"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// Redis 原子固定窗口限流，多实例共享；缓存故障时拒绝登录。
func checkLoginRate(ctx context.Context, username, ip string) error {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return exception.Error("无法识别登录IP", 403)
	}
	ipHash := hashutil.SHA256(parsed.String())
	accountHash := hashutil.SHA256(strings.ToLower(strings.TrimSpace(username)))
	window := time.Minute
	for _, item := range []struct {
		key   string
		limit int64
	}{
		{"admin:login:ip:" + ipHash, 60},
		{"admin:login:account-ip:" + accountHash + ":" + ipHash, 10},
		{"admin:login:account:" + accountHash, 30},
	} {
		count, err := cache.IncrementWithTTL(ctx, item.key, 1, window, cache.Prefix("login-rate"))
		if err != nil {
			g.Log().Warningf(ctx, "登录限流服务异常: %v", err)
			return exception.Error("登录服务暂不可用，请稍后重试", 503)
		}
		if count > item.limit {
			return exception.Error("登录尝试过于频繁，请稍后重试", 429)
		}
	}
	return nil
}
