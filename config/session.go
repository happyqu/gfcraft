package config

import (
	"context"
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"
)

type sessionBindingKey struct{}

type sessionBinding struct {
	manager      *gsession.Manager
	cookieOutput bool
}

func ConfigureSession(ctx context.Context, s *ghttp.Server) error {
	driver := g.Cfg().MustGet(ctx, "session.driver", "redis").String()
	if driver != "redis" {
		return fmt.Errorf("invalid config session.driver=%q, expected redis", driver)
	}

	lifetime, err := SessionLifetime(ctx)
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

	group, err := SessionRedisGroup(ctx)
	if err != nil {
		return err
	}
	prefix := RedisPrefix(ctx, "session")
	storage := gsession.NewStorageRedis(g.Redis(group), prefix)
	s.SetSessionStorage(storage)
	binding := sessionBinding{
		manager:      gsession.New(lifetime, storage),
		cookieOutput: g.Cfg().MustGet(ctx, "server.sessionCookieOutput", true).Bool(),
	}
	s.BindMiddlewareDefault(func(r *ghttp.Request) {
		r.SetCtx(context.WithValue(r.Context(), sessionBindingKey{}, binding))
		r.Middleware.Next()
	})
	return nil
}

// SessionRedisGroup resolves the Redis group used by HTTP sessions and readiness.
func SessionRedisGroup(ctx context.Context) (string, error) {
	value, err := g.Cfg().Get(ctx, "session.connection", "session")
	if err != nil {
		return "", err
	}
	if value.String() == "" {
		return gredis.DefaultGroupName, nil
	}
	return value.String(), nil
}

// PersistSession saves session changes before the handler reports success.
func PersistSession(r *ghttp.Request, values map[string]any) error {
	ctx := r.Context()
	binding, ok := ctx.Value(sessionBindingKey{}).(sessionBinding)
	if !ok {
		return fmt.Errorf("request has no configured session storage")
	}
	id, err := r.Session.Id()
	if err != nil {
		return err
	}
	current, err := r.Session.Data()
	if err != nil {
		return err
	}
	data := make(map[string]any, len(current)+len(values))
	maps.Copy(data, current)
	maps.Copy(data, values)
	manager := binding.manager
	if err := manager.GetStorage().SetSession(ctx, id, gmap.NewStrAnyMapFrom(data), manager.GetTTL()); err != nil {
		return err
	}
	// Reset the request session to the committed state so GoFrame's deferred
	// close leaves the stored snapshot alone unless the handler changes it again.
	r.Session = manager.New(ctx, id)
	if binding.cookieOutput && id != r.GetSessionId() {
		r.Cookie.SetSessionId(id)
	}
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

// SessionLifetime 是业务 Session 的服务端有效期，与后台登录凭据独立。
func SessionLifetime(ctx context.Context) (time.Duration, error) {
	return configSeconds(ctx, "session.lifetime", "86400")
}

func configSeconds(ctx context.Context, key string, defaultValue string) (time.Duration, error) {
	value := g.Cfg().MustGet(ctx, key, defaultValue).String()
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid config %s=%q, expected seconds: %w", key, value, err)
	}
	if seconds <= 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0, fmt.Errorf("invalid config %s=%q, expected positive seconds within time.Duration range", key, value)
	}
	return time.Duration(seconds) * time.Second, nil
}
