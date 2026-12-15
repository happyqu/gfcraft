package redislock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	// ErrBusy 表示锁已被其它租约持有。
	ErrBusy = errors.New("redis lock is busy")

	// ErrNotHeld 表示当前租约已经释放、过期或不再持有该锁。
	ErrNotHeld = errors.New("redis lock is not held")
)

const (
	defaultRedisGroup = "default"
	defaultPollDelay  = 50 * time.Millisecond
	minTTL            = time.Millisecond
)

const unlockScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`

const extendScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
return 0
`

type Option func(*config)

type config struct {
	group     string
	wait      time.Duration
	autoRenew bool
	redis     *gredis.Redis
}

// Group 指定 Redis 配置组。未指定时使用 redis.default。
func Group(name string) Option {
	return func(c *config) {
		c.group = name
	}
}

// Wait 在指定时间内等待锁释放。未指定时只尝试一次。
func Wait(timeout time.Duration) Option {
	return func(c *config) {
		c.wait = timeout
	}
}

// AutoRenew 自动续期锁。推荐只在 WithLock 中使用。
func AutoRenew() Option {
	return func(c *config) {
		c.autoRenew = true
	}
}

// WithRedis 使用指定的 GoFrame Redis 客户端。主要用于测试或特殊连接。
func WithRedis(redis *gredis.Redis) Option {
	return func(c *config) {
		c.redis = redis
	}
}

// Lease 表示一次已经获得的锁租约。
type Lease struct {
	redis *gredis.Redis
	key   string
	token string
	ttl   time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	mu         sync.Mutex
	released   bool
	renewStop  func()
	renewTimer *time.Timer
	renewErr   error
}

// Lock 立即尝试获取锁。需要等待时传入 Wait(timeout)。
func Lock(ctx context.Context, key string, ttl time.Duration, opts ...Option) (*Lease, error) {
	cfg, err := newConfig(opts...)
	if err != nil {
		return nil, err
	}
	if err := validateLockInput(key, ttl); err != nil {
		return nil, err
	}

	redis, err := cfg.client()
	if err != nil {
		return nil, err
	}
	token, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("generate redis lock token: %w", err)
	}

	parent := nonNilContext(ctx)
	deadline := time.Now().Add(cfg.wait)
	for {
		ok, err := acquire(parent, redis, key, token, ttl)
		if err != nil {
			return nil, fmt.Errorf("acquire redis lock %q: %w", key, err)
		}
		if ok {
			leaseCtx, cancel := context.WithCancel(parent)
			lease := &Lease{
				redis:  redis,
				key:    key,
				token:  token,
				ttl:    ttl,
				ctx:    leaseCtx,
				cancel: cancel,
			}
			if cfg.autoRenew {
				lease.startAutoRenew()
			}
			return lease, nil
		}
		if cfg.wait <= 0 {
			return nil, fmt.Errorf("acquire redis lock %q: %w", key, ErrBusy)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Errorf("acquire redis lock %q: %w", key, ErrBusy)
		}
		if err := sleep(parent, minDuration(defaultPollDelay, remaining)); err != nil {
			return nil, fmt.Errorf("wait for redis lock %q: %w", key, err)
		}
	}
}

// WithLock 获取锁后执行 fn，并在 fn 返回或 panic 时释放锁。panic 会继续向上传播。
func WithLock(ctx context.Context, key string, ttl time.Duration, fn func(context.Context) error, opts ...Option) (err error) {
	if fn == nil {
		return errors.New("redis lock callback is nil")
	}

	lease, err := Lock(ctx, key, ttl, opts...)
	if err != nil {
		return err
	}

	defer func() {
		releaseErr := lease.Release()
		if err != nil {
			return
		}
		if renewErr := lease.RenewError(); renewErr != nil {
			err = fmt.Errorf("renew redis lock %q: %w", key, renewErr)
			return
		}
		if releaseErr != nil {
			// 回调已经成功，单纯解锁异常不能被当成业务回滚。
			g.Log().Warningf(context.WithoutCancel(lease.Context()), "redis lock release after successful callback: %v", releaseErr)
		}
	}()
	return fn(lease.Context())
}

// Ping 检查锁使用的 Redis 连接是否可用。
func Ping(ctx context.Context, opts ...Option) error {
	cfg, err := newConfig(opts...)
	if err != nil {
		return err
	}
	redis, err := cfg.client()
	if err != nil {
		return err
	}
	if _, err := redis.Do(nonNilContext(ctx), "PING"); err != nil {
		return fmt.Errorf("ping redis lock store: %w", err)
	}
	return nil
}

// Context 返回锁租约的生命周期 context。
func (l *Lease) Context() context.Context {
	if l == nil || l.ctx == nil {
		return context.Background()
	}
	return l.ctx
}

// Release 释放锁。重复调用是安全的。
func (l *Lease) Release() error {
	if l == nil {
		return nil
	}
	if l.redis == nil {
		l.cancelLease()
		return nil
	}

	l.mu.Lock()
	if l.released {
		stopRenew := l.renewStop
		l.renewStop = nil
		l.mu.Unlock()
		if stopRenew != nil {
			stopRenew()
		}
		l.cancelLease()
		return nil
	}
	l.released = true
	stopRenew := l.renewStop
	l.renewStop = nil
	l.mu.Unlock()

	if stopRenew != nil {
		stopRenew()
	}
	defer l.cancelLease()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(l.Context()), 5*time.Second)
	defer cancel()
	ok, err := release(ctx, l.redis, l.key, l.token)
	if err != nil {
		return fmt.Errorf("release redis lock %q: %w", l.key, err)
	}
	if !ok {
		return fmt.Errorf("release redis lock %q: %w", l.key, ErrNotHeld)
	}
	return nil
}

// Extend 延长锁 TTL。锁已经丢失或释放时返回 ErrNotHeld。
func (l *Lease) Extend(ttl time.Duration) error {
	if l == nil || l.redis == nil {
		return ErrNotHeld
	}
	if ttl < minTTL {
		return fmt.Errorf("redis lock ttl must be at least %s", minTTL)
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	return l.extendLocked(ttl)
}

// extendLocked serializes Redis renewal and timer updates with manual Extend and Release.
func (l *Lease) extendLocked(ttl time.Duration) error {
	if l.released {
		return ErrNotHeld
	}

	ok, err := extend(l.Context(), l.redis, l.key, l.token, ttl)
	if err != nil {
		return fmt.Errorf("extend redis lock %q: %w", l.key, err)
	}
	if !ok {
		l.markLostLocked(ErrNotHeld)
		return ErrNotHeld
	}
	l.ttl = ttl
	if l.renewTimer != nil {
		l.renewTimer.Reset(renewInterval(ttl))
	}
	return nil
}

// Valid 判断锁是否仍由当前租约持有。
func (l *Lease) Valid() (bool, error) {
	if l == nil || l.redis == nil {
		return false, nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.released {
		return false, nil
	}

	valid, err := valid(l.Context(), l.redis, l.key, l.token)
	if err != nil {
		return false, fmt.Errorf("check redis lock %q: %w", l.key, err)
	}
	if !valid {
		l.markLostLocked(ErrNotHeld)
	}
	return valid, nil
}

// RenewError 返回自动续期时遇到的错误。
func (l *Lease) RenewError() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.renewErr
}

func (l *Lease) startAutoRenew() {
	timer := time.NewTimer(renewInterval(l.ttl))
	l.renewTimer = timer

	done := make(chan struct{})
	stopped := make(chan struct{})
	var stopOnce sync.Once

	l.renewStop = func() {
		stopOnce.Do(func() {
			close(done)
			<-stopped
		})
	}

	go func() {
		defer close(stopped)
		defer timer.Stop()

		for {
			select {
			case <-done:
				return
			case <-l.Context().Done():
				return
			case <-timer.C:
				l.mu.Lock()
				err := l.extendLocked(l.ttl)
				if err != nil {
					l.markLostLocked(err)
				}
				l.mu.Unlock()
				if err != nil {
					return
				}
			}
		}
	}()
}

func renewInterval(ttl time.Duration) time.Duration {
	// Redis truncates PX TTLs to milliseconds; renew halfway through that effective TTL.
	return time.Duration(ttl.Milliseconds()) * time.Millisecond / 2
}

func (l *Lease) markLostLocked(err error) {
	if l.released {
		return
	}
	l.released = true
	l.renewErr = err
	l.cancelLease()
}

func (l *Lease) cancelLease() {
	if l.cancel != nil {
		l.cancel()
	}
}

func newConfig(opts ...Option) (config, error) {
	cfg := config{
		group: defaultRedisGroup,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.group == "" {
		cfg.group = defaultRedisGroup
	}
	if cfg.wait < 0 {
		return config{}, errors.New("redis lock wait timeout must not be negative")
	}
	if cfg.redis == nil {
		cfg.redis = g.Redis(cfg.group)
	}
	if cfg.redis == nil {
		return config{}, errors.New("redis lock redis client is nil")
	}
	return cfg, nil
}

func (c config) client() (*gredis.Redis, error) {
	if c.redis == nil {
		return nil, errors.New("redis lock redis client is nil")
	}
	return c.redis, nil
}

func validateLockInput(key string, ttl time.Duration) error {
	if key == "" {
		return errors.New("redis lock key is empty")
	}
	if ttl < minTTL {
		return fmt.Errorf("redis lock ttl must be at least %s", minTTL)
	}
	return nil
}

func acquire(ctx context.Context, redis *gredis.Redis, key, token string, ttl time.Duration) (bool, error) {
	result, err := redis.Do(ctx, "SET", key, token, "NX", "PX", ttl.Milliseconds())
	if err != nil {
		return false, err
	}
	return result.String() == "OK", nil
}

func release(ctx context.Context, redis *gredis.Redis, key, token string) (bool, error) {
	result, err := redis.Do(ctx, "EVAL", unlockScript, 1, key, token)
	if err != nil {
		return false, err
	}
	return result.Int() == 1, nil
}

func extend(ctx context.Context, redis *gredis.Redis, key, token string, ttl time.Duration) (bool, error) {
	result, err := redis.Do(ctx, "EVAL", extendScript, 1, key, token, ttl.Milliseconds())
	if err != nil {
		return false, err
	}
	return result.Int() == 1, nil
}

func valid(ctx context.Context, redis *gredis.Redis, key, token string) (bool, error) {
	result, err := redis.Do(ctx, "GET", key)
	if err != nil {
		return false, err
	}
	return result.String() == token, nil
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func nonNilContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func sleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
