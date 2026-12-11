package config

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

// CacheRedisGroup is the Redis group used by framework caching and login limits.
const CacheRedisGroup = "cache"

// RedisPrefix combines redis.prefix, app.env and an optional purpose.
// Empty components are omitted. Purpose names such as cache and session live in code.
func RedisPrefix(ctx context.Context, purpose string) string {
	if ctx == nil {
		ctx = context.Background()
	}
	parts := make([]string, 0, 3)
	for _, key := range []string{"redis.prefix", "app.env"} {
		value, err := g.Cfg().Get(ctx, key)
		if err != nil || value.IsNil() {
			continue
		}
		part := value.String()
		if key == "redis.prefix" {
			part = strings.Trim(strings.TrimSpace(part), ":")
		}
		if part != "" {
			parts = append(parts, part)
		}
	}
	if purpose = strings.Trim(strings.TrimSpace(purpose), ":"); purpose != "" {
		parts = append(parts, purpose)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ":") + ":"
}

// RedisKey namespaces direct Redis operations with the configured application environment.
func RedisKey(ctx context.Context, key string) string {
	return RedisPrefix(ctx, "") + key
}
