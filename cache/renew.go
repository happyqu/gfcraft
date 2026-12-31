package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
)

const getAndRenewScript = `
local value = redis.call("GET", KEYS[1])
if not value then
	return false
end
local remaining = redis.call("PTTL", KEYS[1])
if remaining < 0 then
	return false
end
local lifetime = tonumber(ARGV[1])
local interval = tonumber(ARGV[2])
if remaining > lifetime or remaining <= lifetime - interval then
	redis.call("PEXPIRE", KEYS[1], lifetime)
end
return value
`

// GetAndRenew 原子读取有期限的缓存，在 TTL 已减少至少 interval 时恢复至 lifetime。
// 配置缩短时将超出 lifetime 的 TTL 收敛至新值。不存在或永久保存的 key 返回 ErrMiss。
// 仅修改现有 key 的 TTL，不会创建或恢复已删除的值。
func GetAndRenew[T any](ctx context.Context, key string, lifetime, interval time.Duration, opts ...Option) (T, error) {
	var zero T
	if lifetime < time.Millisecond || interval < time.Millisecond || interval.Milliseconds() >= lifetime.Milliseconds() {
		return zero, ErrInvalidTTL
	}
	st, err := newStore(ctx, opts...)
	if err != nil {
		return zero, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return zero, err
	}
	value, err := st.redis.Do(nonNilContext(ctx), "EVAL", getAndRenewScript, 1, fullKey, lifetime.Milliseconds(), interval.Milliseconds())
	if err != nil {
		return zero, fmt.Errorf("get and renew cache %q: %w", key, err)
	}
	if value.IsNil() {
		return zero, ErrMiss
	}
	var out T
	if err := gjson.Unmarshal(value.Bytes(), &out); err != nil {
		return zero, fmt.Errorf("unmarshal cache %q: %w", key, err)
	}
	return out, nil
}
