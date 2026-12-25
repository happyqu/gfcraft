package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/redislock"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	// ErrMiss 表示缓存不存在。
	ErrMiss = errors.New("cache miss")

	// ErrInvalidKey 表示 key 为空。
	ErrInvalidKey = errors.New("cache key is empty")

	// ErrInvalidTTL 表示 TTL 不符合当前操作要求。
	ErrInvalidTTL = errors.New("cache ttl is invalid")
)

const defaultGroup = appconfig.CacheRedisGroup

const deleteIfEqualScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
 return redis.call("DEL", KEYS[1])
end
return 0
`

const pullScript = `
local value = redis.call("GET", KEYS[1])
if value then
	redis.call("DEL", KEYS[1])
end
return value
`

const incrementWithTTLScript = `
redis.call("INCRBY", KEYS[1], ARGV[1])
if redis.call("PTTL", KEYS[1]) < 0 then
	redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
return redis.call("GET", KEYS[1])
`

type Option func(*config)

type config struct {
	group  string
	prefix *string
	redis  *gredis.Redis
}

type store struct {
	redis     *gredis.Redis
	prefix    string
	flushable bool
}

// Group 指定 Redis 配置组。默认使用 redis.cache。
func Group(name string) Option {
	return func(c *config) {
		c.group = name
	}
}

// Prefix 覆盖默认的 cache 用途标识，仍保留公共前缀和环境隔离。
func Prefix(value string) Option {
	return func(c *config) {
		c.prefix = &value
	}
}

// WithRedis 使用指定 GoFrame Redis 客户端，主要用于测试或特殊连接。
func WithRedis(redis *gredis.Redis) Option {
	return func(c *config) {
		c.redis = redis
	}
}

// Put 写入缓存。ttl 为 0 表示永久保存，正数 TTL 至少为 1ms。
func Put(ctx context.Context, key string, value any, ttl time.Duration, opts ...Option) error {
	if !validTTL(ttl) {
		return ErrInvalidTTL
	}

	st, err := newStore(ctx, opts...)
	if err != nil {
		return err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return err
	}

	data, err := marshal(key, value)
	if err != nil {
		return err
	}

	if ttl == 0 {
		_, err = st.redis.Do(nonNilContext(ctx), "SET", fullKey, data)
	} else {
		_, err = st.redis.Do(nonNilContext(ctx), "SET", fullKey, data, "PX", ttl.Milliseconds())
	}
	if err != nil {
		return fmt.Errorf("put cache %q: %w", key, err)
	}
	return nil
}

// Add 仅在 key 不存在时写入缓存。返回 false 表示 key 已存在。正数 TTL 至少为 1ms。
func Add(ctx context.Context, key string, value any, ttl time.Duration, opts ...Option) (bool, error) {
	if !validTTL(ttl) {
		return false, ErrInvalidTTL
	}

	st, err := newStore(ctx, opts...)
	if err != nil {
		return false, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return false, err
	}

	data, err := marshal(key, value)
	if err != nil {
		return false, err
	}

	var result *gvar.Var
	if ttl == 0 {
		result, err = st.redis.Do(nonNilContext(ctx), "SET", fullKey, data, "NX")
	} else {
		result, err = st.redis.Do(nonNilContext(ctx), "SET", fullKey, data, "NX", "PX", ttl.Milliseconds())
	}
	if err != nil {
		return false, fmt.Errorf("add cache %q: %w", key, err)
	}
	return strings.EqualFold(result.String(), "OK"), nil
}

// Forever 永久写入缓存。
func Forever(ctx context.Context, key string, value any, opts ...Option) error {
	return Put(ctx, key, value, 0, opts...)
}

// Get 读取缓存并反序列化为指定类型。
func Get[T any](ctx context.Context, key string, opts ...Option) (T, error) {
	var zero T

	st, err := newStore(ctx, opts...)
	if err != nil {
		return zero, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return zero, err
	}

	value, err := st.redis.Get(nonNilContext(ctx), fullKey)
	if err != nil {
		return zero, fmt.Errorf("get cache %q: %w", key, err)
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

// Has 判断 key 是否存在。
func Has(ctx context.Context, key string, opts ...Option) (bool, error) {
	st, err := newStore(ctx, opts...)
	if err != nil {
		return false, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return false, err
	}
	result, err := st.redis.Do(nonNilContext(ctx), "EXISTS", fullKey)
	if err != nil {
		return false, fmt.Errorf("has cache %q: %w", key, err)
	}
	return result.Int() > 0, nil
}

// Remember 先读缓存，未命中时调用 loader 并按 ttl 写回。
func Remember[T any](ctx context.Context, key string, ttl time.Duration, loader func(context.Context) (T, error), opts ...Option) (T, error) {
	if !validTTL(ttl) {
		var zero T
		return zero, ErrInvalidTTL
	}
	return remember(ctx, key, ttl, loader, opts...)
}

// RememberLocked 为热点缓存提供跨进程的未命中合并。普通 Remember 保持原有行为。
// wait 控制竞争等待时间；同一 key 的 loader 不应递归调用自身。
func RememberLocked[T any](ctx context.Context, key string, ttl, wait time.Duration, loader func(context.Context) (T, error), opts ...Option) (T, error) {
	var zero T
	if !validTTL(ttl) {
		return zero, ErrInvalidTTL
	}
	if loader == nil {
		return zero, errors.New("cache loader is nil")
	}
	value, err := Get[T](ctx, key, opts...)
	if err == nil || !errors.Is(err, ErrMiss) {
		return value, err
	}
	st, err := newStore(ctx, opts...)
	if err != nil {
		return zero, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return zero, err
	}
	// 锁与缓存使用同一个 Redis 客户端，但采用独立命名空间。
	lockKey := appconfig.RedisPrefix(nonNilContext(ctx), "cache-fill") + fullKey
	err = redislock.WithLock(nonNilContext(ctx), lockKey, 30*time.Second, func(lockCtx context.Context) error {
		// 拿到锁后再次读缓存，避免等待者重复加载。
		var loadErr error
		value, loadErr = remember(lockCtx, key, ttl, loader, opts...)
		return loadErr
	}, redislock.WithRedis(st.redis), redislock.Wait(wait), redislock.AutoRenew())
	return value, err
}

// RememberForever 先读缓存，未命中时调用 loader 并永久写回。
func RememberForever[T any](ctx context.Context, key string, loader func(context.Context) (T, error), opts ...Option) (T, error) {
	return remember(ctx, key, 0, loader, opts...)
}

// Forget 删除缓存。不存在的 key 会被忽略。
func Forget(ctx context.Context, key string, opts ...Option) error {
	st, err := newStore(ctx, opts...)
	if err != nil {
		return err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return err
	}
	if _, err := st.redis.Do(nonNilContext(ctx), "DEL", fullKey); err != nil {
		return fmt.Errorf("forget cache %q: %w", key, err)
	}
	return nil
}

// Pull 原子读取缓存并删除。即使反序列化失败，缓存也已经删除。
func Pull[T any](ctx context.Context, key string, opts ...Option) (T, error) {
	var zero T
	st, err := newStore(ctx, opts...)
	if err != nil {
		return zero, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return zero, err
	}
	value, err := st.redis.Do(nonNilContext(ctx), "EVAL", pullScript, 1, fullKey)
	if err != nil {
		return zero, fmt.Errorf("pull cache %q: %w", key, err)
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

// DeleteIfEqual 仅在值与预期的 JSON 编码一致时原子删除，避免误删并发写入的新值。
func DeleteIfEqual(ctx context.Context, key string, expected any, opts ...Option) (bool, error) {
	st, err := newStore(ctx, opts...)
	if err != nil {
		return false, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return false, err
	}
	data, err := marshal(key, expected)
	if err != nil {
		return false, err
	}
	result, err := st.redis.Do(nonNilContext(ctx), "EVAL", deleteIfEqualScript, 1, fullKey, data)
	if err != nil {
		return false, fmt.Errorf("conditional delete cache %q: %w", key, err)
	}
	return result.Int() == 1, nil
}

// Flush 仅清理当前 Redis 连接上的指定缓存命名空间，不清空整个 DB。
// SCAN 分批遍历，避免 KEYS 或全库删除；并发写入的缓存可能保留。
func Flush(ctx context.Context, opts ...Option) error {
	ctx = nonNilContext(ctx)
	st, err := newStore(ctx, opts...)
	if err != nil {
		return err
	}
	// 空用途标识可能覆盖会话、锁和其他非缓存数据，禁止批量清理。
	if !st.flushable {
		return errors.New("cache flush requires a non-empty purpose")
	}
	pattern := escapeScanPattern(st.prefix) + "*"
	cursor := "0"
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		result, err := st.redis.Do(ctx, "SCAN", cursor, "MATCH", pattern, "COUNT", 256)
		if err != nil {
			return fmt.Errorf("scan cache namespace: %w", err)
		}
		if result == nil {
			return errors.New("invalid Redis SCAN response")
		}
		values := result.Vars()
		if len(values) != 2 {
			return errors.New("invalid Redis SCAN response")
		}
		keys := values[1].Strings()
		batch := make([]any, 0, 128)
		for _, key := range keys {
			// Defense in depth: never delete a key outside the literal namespace.
			if !strings.HasPrefix(key, st.prefix) {
				continue
			}
			batch = append(batch, key)
			if len(batch) == 128 {
				if _, err := st.redis.Do(ctx, "UNLINK", batch...); err != nil {
					return fmt.Errorf("unlink cache keys: %w", err)
				}
				batch = batch[:0]
			}
		}
		if len(batch) > 0 {
			if _, err := st.redis.Do(ctx, "UNLINK", batch...); err != nil {
				return fmt.Errorf("unlink cache keys: %w", err)
			}
		}
		cursor = values[0].String()
		if cursor == "0" {
			return nil
		}
		if cursor == "" {
			return errors.New("invalid Redis SCAN cursor")
		}
	}
}

// Redis MATCH uses glob syntax, but namespace components are literal strings.
func escapeScanPattern(prefix string) string {
	return strings.NewReplacer(
		"\\", "\\\\",
		"*", "\\*",
		"?", "\\?",
		"[", "\\[",
		"]", "\\]",
	).Replace(prefix)
}

// Increment 递增整数缓存值。amount 传 0 时按 1 处理。
func Increment(ctx context.Context, key string, amount int64, opts ...Option) (int64, error) {
	if amount == 0 {
		amount = 1
	}
	return incrementBy(ctx, key, amount, opts...)
}

// IncrementWithTTL 原子递增，并在 key 新建或没有 TTL 时设置过期时间。TTL 至少为 1ms。
func IncrementWithTTL(ctx context.Context, key string, amount int64, ttl time.Duration, opts ...Option) (int64, error) {
	if ttl < time.Millisecond {
		return 0, ErrInvalidTTL
	}
	if amount == 0 {
		amount = 1
	}

	st, err := newStore(ctx, opts...)
	if err != nil {
		return 0, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return 0, err
	}
	result, err := st.redis.Do(nonNilContext(ctx), "EVAL", incrementWithTTLScript, 1, fullKey, amount, ttl.Milliseconds())
	if err != nil {
		return 0, fmt.Errorf("increment cache %q with ttl: %w", key, err)
	}
	return result.Int64(), nil
}

// Decrement 递减整数缓存值。amount 传 0 时按 1 处理。
func Decrement(ctx context.Context, key string, amount int64, opts ...Option) (int64, error) {
	if amount == 0 {
		amount = 1
	}
	if amount < 0 {
		amount = -amount
	}
	return incrementBy(ctx, key, -amount, opts...)
}

// PutMany 批量写入缓存。ttl 为 0 表示永久保存。
func PutMany(ctx context.Context, values map[string]any, ttl time.Duration, opts ...Option) error {
	if !validTTL(ttl) {
		return ErrInvalidTTL
	}
	for key, value := range values {
		if err := Put(ctx, key, value, ttl, opts...); err != nil {
			return err
		}
	}
	return nil
}

// Many 批量读取同一类型的缓存。未命中的 key 不会出现在返回 map 中。
func Many[T any](ctx context.Context, keys []string, opts ...Option) (map[string]T, error) {
	result := make(map[string]T, len(keys))
	if len(keys) == 0 {
		return result, nil
	}

	st, err := newStore(ctx, opts...)
	if err != nil {
		return nil, err
	}
	fullKeys := make([]any, 0, len(keys))
	for _, key := range keys {
		fullKey, err := st.key(key)
		if err != nil {
			return nil, err
		}
		fullKeys = append(fullKeys, fullKey)
	}

	values, err := st.redis.Do(nonNilContext(ctx), "MGET", fullKeys...)
	if err != nil {
		return nil, fmt.Errorf("many cache keys: %w", err)
	}
	for i, value := range values.Vars() {
		if value.IsNil() {
			continue
		}
		var item T
		if err := gjson.Unmarshal(value.Bytes(), &item); err != nil {
			return nil, fmt.Errorf("unmarshal cache %q: %w", keys[i], err)
		}
		result[keys[i]] = item
	}
	return result, nil
}

func remember[T any](ctx context.Context, key string, ttl time.Duration, loader func(context.Context) (T, error), opts ...Option) (T, error) {
	if loader == nil {
		var zero T
		return zero, errors.New("cache loader is nil")
	}

	value, err := Get[T](ctx, key, opts...)
	if err == nil {
		return value, nil
	}
	if !errors.Is(err, ErrMiss) {
		var zero T
		return zero, err
	}

	value, err = loader(nonNilContext(ctx))
	if err != nil {
		var zero T
		return zero, fmt.Errorf("load cache %q: %w", key, err)
	}
	if err := Put(ctx, key, value, ttl, opts...); err != nil {
		return value, err
	}
	return value, nil
}

func incrementBy(ctx context.Context, key string, delta int64, opts ...Option) (int64, error) {
	st, err := newStore(ctx, opts...)
	if err != nil {
		return 0, err
	}
	fullKey, err := st.key(key)
	if err != nil {
		return 0, err
	}
	result, err := st.redis.Do(nonNilContext(ctx), "INCRBY", fullKey, delta)
	if err != nil {
		return 0, fmt.Errorf("increment cache %q: %w", key, err)
	}
	return result.Int64(), nil
}

func newStore(ctx context.Context, opts ...Option) (*store, error) {
	cfg := config{group: defaultGroup}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.group == "" {
		cfg.group = defaultGroup
	}
	if cfg.redis == nil {
		cfg.redis = g.Redis(cfg.group)
	}
	if cfg.redis == nil {
		return nil, errors.New("cache redis client is nil")
	}

	prefix := defaultGroup
	if cfg.prefix != nil {
		prefix = *cfg.prefix
	}
	return &store{
		redis:     cfg.redis,
		prefix:    appconfig.RedisPrefix(nonNilContext(ctx), prefix),
		flushable: strings.Trim(strings.TrimSpace(prefix), ":") != "",
	}, nil
}

func (s *store) key(key string) (string, error) {
	if key == "" {
		return "", ErrInvalidKey
	}
	return s.prefix + key, nil
}

func marshal(key string, value any) ([]byte, error) {
	data, err := gjson.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal cache %q: %w", key, err)
	}
	return data, nil
}

func validTTL(ttl time.Duration) bool {
	return ttl == 0 || ttl >= time.Millisecond
}

func nonNilContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
