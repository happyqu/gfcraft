package config

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"
)

func ConfigureSession(ctx context.Context, s *ghttp.Server) error {
	driver := g.Cfg().MustGet(ctx, "session.driver", "redis").String()
	if driver != "redis" {
		return fmt.Errorf("invalid config session.driver=%q, expected redis", driver)
	}

	lifetime, err := configSeconds(ctx, "session.lifetime", "86400")
	if err != nil {
		return err
	}
	cookieMaxAge := lifetime
	if g.Cfg().MustGet(ctx, "session.expireOnClose", false).Bool() {
		cookieMaxAge = 0
	}
	sameSite, err := configSameSite(ctx)
	if err != nil {
		return err
	}

	if err = s.SetConfigWithMap(map[string]any{
		"cookiePath":     g.Cfg().MustGet(ctx, "session.path", "/").String(),
		"cookieDomain":   g.Cfg().MustGet(ctx, "session.domain", "").String(),
		"cookieSameSite": sameSite,
		"cookieSecure":   g.Cfg().MustGet(ctx, "session.secure", false).Bool(),
		"cookieHttpOnly": g.Cfg().MustGet(ctx, "session.httpOnly", true).Bool(),
	}); err != nil {
		return err
	}

	s.SetSessionIdName(g.Cfg().MustGet(ctx, "session.cookie", "gfsessionid").String())
	s.SetSessionMaxAge(lifetime)
	s.SetSessionCookieMaxAge(cookieMaxAge)

	group := g.Cfg().MustGet(ctx, "session.connection", "session").String()
	prefix := RedisPrefix(ctx, "session")
	s.SetSessionStorage(gsession.NewStorageRedis(g.Redis(group), prefix))
	return nil
}

func configSameSite(ctx context.Context) (string, error) {
	value := strings.ToLower(g.Cfg().MustGet(ctx, "session.sameSite", "lax").String())
	switch value {
	case "", "lax", "strict", "none":
		return value, nil
	default:
		return "", fmt.Errorf("invalid config session.sameSite=%q, expected lax, strict, none or empty", value)
	}
}

func configSeconds(ctx context.Context, key string, defaultValue string) (time.Duration, error) {
	value := g.Cfg().MustGet(ctx, key, defaultValue).String()
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid config %s=%q, expected seconds: %w", key, value, err)
	}
	return time.Duration(seconds) * time.Second, nil
}
