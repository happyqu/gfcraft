package cache

import (
	"context"
	"errors"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestInvalidTTL(t *testing.T) {
	ctx := context.Background()
	for _, ttl := range []time.Duration{-time.Second, -time.Nanosecond, time.Nanosecond, time.Millisecond - 1} {
		t.Run(ttl.String(), func(t *testing.T) {
			// Invalid TTLs must be rejected before connecting or running a loader.
			opts := []Option{func(*config) { t.Fatal("invalid TTL reached store initialization") }}
			if err := Put(ctx, "key", 1, ttl, opts...); !errors.Is(err, ErrInvalidTTL) {
				t.Fatalf("Put: %v", err)
			}
			if _, err := Add(ctx, "key", 1, ttl, opts...); !errors.Is(err, ErrInvalidTTL) {
				t.Fatalf("Add: %v", err)
			}
			if _, err := Remember(ctx, "key", ttl, func(context.Context) (int, error) {
				t.Fatal("invalid TTL called loader")
				return 0, nil
			}, opts...); !errors.Is(err, ErrInvalidTTL) {
				t.Fatalf("Remember: %v", err)
			}
			for _, values := range []map[string]any{nil, {"key": 1}} {
				if err := PutMany(ctx, values, ttl, opts...); !errors.Is(err, ErrInvalidTTL) {
					t.Fatalf("PutMany: %v", err)
				}
			}
			if _, err := IncrementWithTTL(ctx, "key", 1, ttl, opts...); !errors.Is(err, ErrInvalidTTL) {
				t.Fatalf("IncrementWithTTL: %v", err)
			}
		})
	}
	if _, err := IncrementWithTTL(ctx, "key", 1, 0); !errors.Is(err, ErrInvalidTTL) {
		t.Fatalf("IncrementWithTTL with zero TTL: %v", err)
	}
}

// Set CACHE_TEST_REDIS_ADDR to an isolated Redis instance to run command-level regressions.
func TestCacheRedisRegressions(t *testing.T) {
	address := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR to run Redis integration tests")
	}
	client, err := gredis.New(&gredis.Config{Address: address, Protocol: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	opts := []Option{WithRedis(client), Prefix("cache-test:" + t.Name() + ":" + time.Now().Format("150405.000000000"))}
	t.Cleanup(func() {
		for _, key := range []string{"token", "decode", "counter", "ttl", "permanent", "coalesced"} {
			if err := Forget(context.Background(), key, opts...); err != nil {
				t.Error(err)
			}
		}
	})

	t.Run("locked remember coalesces concurrent misses", func(t *testing.T) {
		const workers = 8
		var calls atomic.Int32
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				value, err := RememberLocked(ctx, "coalesced", time.Minute, 5*time.Second, func(context.Context) (int, error) {
					calls.Add(1)
					time.Sleep(100 * time.Millisecond)
					return 42, nil
				}, opts...)
				if err != nil || value != 42 {
					t.Errorf("RememberLocked = %d, %v", value, err)
				}
			}()
		}
		close(start)
		wg.Wait()
		if calls.Load() != 1 {
			t.Fatalf("loader called %d times, want 1", calls.Load())
		}
	})

	t.Run("pull consumes once", func(t *testing.T) {
		if err := Put(ctx, "token", "one-time-token", time.Minute, opts...); err != nil {
			t.Fatal(err)
		}
		type outcome struct {
			value string
			err   error
		}
		const workers = 32
		results := make(chan outcome, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				value, err := Pull[string](ctx, "token", opts...)
				results <- outcome{value, err}
			}()
		}
		close(start)
		wg.Wait()
		close(results)
		successes := 0
		for result := range results {
			if result.err == nil {
				successes++
				if result.value != "one-time-token" {
					t.Errorf("unexpected value %q", result.value)
				}
			} else if !errors.Is(result.err, ErrMiss) {
				t.Error(result.err)
			}
		}
		if successes != 1 {
			t.Fatalf("successful consumers = %d; want 1", successes)
		}
		if _, err := Get[string](ctx, "token", opts...); !errors.Is(err, ErrMiss) {
			t.Fatalf("consumed token: %v", err)
		}
	})

	t.Run("pull decode error still consumes", func(t *testing.T) {
		if err := Put(ctx, "decode", "not an integer", time.Minute, opts...); err != nil {
			t.Fatal(err)
		}
		if _, err := Pull[int](ctx, "decode", opts...); err == nil || errors.Is(err, ErrMiss) {
			t.Fatalf("expected decoding error, got %v", err)
		}
		if _, err := Get[string](ctx, "decode", opts...); !errors.Is(err, ErrMiss) {
			t.Fatalf("consumed undecodable value: %v", err)
		}
	})

	t.Run("increment preserves int64 precision and ttl", func(t *testing.T) {
		st, err := newStore(ctx, opts...)
		if err != nil {
			t.Fatal(err)
		}
		fullKey, err := st.key("counter")
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			seed, delta, want int64
		}{
			{1 << 53, 1, 1<<53 + 1},
			{math.MaxInt64 - 1, 1, math.MaxInt64},
			{math.MinInt64 + 1, -1, math.MinInt64},
		} {
			if err := Forever(ctx, "counter", test.seed, opts...); err != nil {
				t.Fatal(err)
			}
			if got, err := IncrementWithTTL(ctx, "counter", test.delta, time.Minute, opts...); err != nil || got != test.want {
				t.Fatalf("increment %d by %d: got %d, %v; want %d", test.seed, test.delta, got, err, test.want)
			}
			if stored, err := Get[int64](ctx, "counter", opts...); err != nil || stored != test.want {
				t.Fatalf("stored = %d, %v; want %d", stored, err, test.want)
			}
		}
		if err := Forget(ctx, "counter", opts...); err != nil {
			t.Fatal(err)
		}
		for _, delta := range []int64{1<<53 + 1, 1} {
			got, err := IncrementWithTTL(ctx, "counter", delta, time.Minute, opts...)
			if err != nil {
				t.Fatal(err)
			}
			stored, err := Get[int64](ctx, "counter", opts...)
			if err != nil || got != stored {
				t.Fatalf("return = %d; stored = %d, %v", got, stored, err)
			}
		}
		pttl, err := client.Do(ctx, "PTTL", fullKey)
		if err != nil || pttl.Int64() <= 0 {
			t.Fatalf("counter TTL = %v, %v", pttl, err)
		}
	})

	t.Run("minimum and permanent ttl", func(t *testing.T) {
		if err := Put(ctx, "ttl", 1, time.Millisecond, opts...); err != nil {
			t.Fatal(err)
		}
		if _, err := Add(ctx, "ttl", 1, time.Millisecond, opts...); err != nil {
			t.Fatal(err)
		}
		if _, err := IncrementWithTTL(ctx, "ttl", 1, time.Millisecond, opts...); err != nil {
			t.Fatal(err)
		}
		if err := Put(ctx, "permanent", 1, 0, opts...); err != nil {
			t.Fatal(err)
		}
		st, err := newStore(ctx, opts...)
		if err != nil {
			t.Fatal(err)
		}
		fullKey, err := st.key("permanent")
		if err != nil {
			t.Fatal(err)
		}
		pttl, err := client.Do(ctx, "PTTL", fullKey)
		if err != nil || pttl.Int64() != -1 {
			t.Fatalf("permanent TTL = %v, %v", pttl, err)
		}
	})
}

func TestCacheKeyNamespace(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	for _, env := range []string{"local", "UAT"} {
		adapter, err := gcfg.NewAdapterContent("app:\n  env: " + env + "\nredis:\n  prefix: billing\n")
		if err != nil {
			t.Fatal(err)
		}
		g.Cfg().SetAdapter(adapter)
		for _, test := range []struct {
			name, purpose string
			opts          []Option
		}{
			{name: "default", purpose: "cache"},
			{name: "alternate connection", purpose: "cache", opts: []Option{Group("default")}},
			{name: "custom purpose", purpose: "worker", opts: []Option{Prefix("worker")}},
		} {
			t.Run(env+"/"+test.name, func(t *testing.T) {
				// No Redis operation is needed to verify the actual store key construction.
				opts := append([]Option{WithRedis(&gredis.Redis{})}, test.opts...)
				st, err := newStore(context.Background(), opts...)
				if err != nil {
					t.Fatal(err)
				}
				got, err := st.key("job:1")
				want := "billing:" + env + ":" + test.purpose + ":job:1"
				if err != nil || got != want {
					t.Fatalf("key = %q, %v; want %q", got, err, want)
				}
			})
		}
	}
}

func TestEscapeScanPattern(t *testing.T) {
	if got := escapeScanPattern(`a*[b]?\c:`); got != `a\*\[b\]\?\\c:` {
		t.Fatalf("escaped pattern = %q", got)
	}
}

func TestFlushRejectsEmptyPurpose(t *testing.T) {
	for _, prefix := range []string{"", " ", "::"} {
		if err := Flush(context.Background(), WithRedis(&gredis.Redis{}), Prefix(prefix)); err == nil {
			t.Fatalf("empty purpose %q accepted", prefix)
		}
	}
}

func TestFlushRedisNamespaceIsolation(t *testing.T) {
	address := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR to run Redis integration tests")
	}
	client, err := gredis.New(&gredis.Config{Address: address, Protocol: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	previous := g.Cfg().GetAdapter()
	app := "flush-test-" + time.Now().Format("150405.000000000")
	adapter, err := gcfg.NewAdapterContent("app:\n  env: test\nredis:\n  prefix: " + app + "\n")
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })

	opts := []Option{WithRedis(client)}
	// A literal glob in a custom purpose must not match another namespace.
	custom := []Option{WithRedis(client), Prefix("module[1]*")}
	similar := []Option{WithRedis(client), Prefix("module1-other")}
	security := []Option{WithRedis(client), Prefix("login-rate")}
	for _, options := range [][]Option{opts, custom, similar, security} {
		options := options
		if err := Forever(ctx, "key", 1, options...); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = Forget(context.Background(), "key", options...) })
	}

	foreignKeys := []string{
		app + ":other:cache:key",
		app + "-other:test:cache:key",
		app + ":test:session:key",
		app + ":test:cache-fill:key",
		app + ":test:casbin:policy-version",
	}
	for _, key := range foreignKeys {
		if _, err := client.Do(ctx, "SET", key, 1, "EX", 60); err != nil {
			t.Fatal(err)
		}
		key := key
		t.Cleanup(func() { _, _ = client.Do(context.Background(), "DEL", key) })
	}
	if err := Flush(ctx, opts...); err != nil {
		t.Fatal(err)
	}
	if exists, err := Has(ctx, "key", opts...); err != nil || exists {
		t.Fatalf("default cache still exists: %v, %v", exists, err)
	}
	if err := Flush(ctx, custom...); err != nil {
		t.Fatal(err)
	}
	if exists, err := Has(ctx, "key", custom...); err != nil || exists {
		t.Fatalf("custom cache still exists: %v, %v", exists, err)
	}
	for _, options := range [][]Option{similar, security} {
		if exists, err := Has(ctx, "key", options...); err != nil || !exists {
			t.Fatalf("foreign namespace removed: %v, %v", exists, err)
		}
	}
	for _, key := range foreignKeys {
		value, err := client.Do(ctx, "EXISTS", key)
		if err != nil || value.Int() != 1 {
			t.Fatalf("foreign key removed: %s, %v, %v", key, value, err)
		}
	}
}
