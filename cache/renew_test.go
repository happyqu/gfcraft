package cache

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
)

func TestGetAndRenewInvalidTTL(t *testing.T) {
	for _, tc := range []struct{ lifetime, interval time.Duration }{
		{0, time.Second}, {time.Second, 0}, {time.Second, time.Second},
		{time.Second, time.Nanosecond}, {time.Second, 2*time.Second},
	} {
		_, err := GetAndRenew[string](t.Context(), "key", tc.lifetime, tc.interval, func(*config) {
			t.Fatal("invalid TTL reached Redis")
		})
		if !errors.Is(err, ErrInvalidTTL) {
			t.Fatalf("invalid durations accepted: %v, %v: %v", tc.lifetime, tc.interval, err)
		}
	}
}

func TestGetAndRenewRedis(t *testing.T) {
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
	opts := []Option{WithRedis(client), Prefix("renew-test:" + time.Now().Format("150405.000000000"))}
	st, err := newStore(ctx, opts...)
	if err != nil {
		t.Fatal(err)
	}
	key := "token"
	fullKey, err := st.key(key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Forget(context.Background(), key, opts...) })
	const lifetime = 2*time.Hour
	const interval = 5*time.Minute
	seed := func(ttl time.Duration) {
		t.Helper()
		if err := Put(ctx, key, "identity", ttl, opts...); err != nil {
			t.Fatal(err)
		}
	}
	remaining := func() int64 {
		t.Helper()
		v, err := client.Do(ctx, "PTTL", fullKey)
		if err != nil {
			t.Fatal(err)
		}
		return v.Int64()
	}
	read := func() {
		t.Helper()
		v, err := GetAndRenew[string](ctx, key, lifetime, interval, opts...)
		if err != nil || v != "identity" {
			t.Fatalf("read = %q, %v", v, err)
		}
	}
	assertMissing := func() {
		t.Helper()
		if _, err := GetAndRenew[string](ctx, key, lifetime, interval, opts...); !errors.Is(err, ErrMiss) {
			t.Fatalf("expected miss, got %v", err)
		}
		if ttl := remaining(); ttl != -2 {
			t.Fatalf("missing token resurrected, TTL=%d", ttl)
		}
	}
	seed(lifetime-time.Minute)
	before := remaining()
	read()
	if after := remaining(); after > before {
		t.Fatalf("unnecessary renewal: %d -> %d", before, after)
	}
	seed(lifetime-2*interval)
	read()
	if ttl := remaining(); ttl < (lifetime-time.Second).Milliseconds() || ttl > lifetime.Milliseconds() {
		t.Fatalf("not renewed: %d", ttl)
	}
	seed(24*time.Hour)
	read()
	if ttl := remaining(); ttl > lifetime.Milliseconds() || ttl < (lifetime-time.Second).Milliseconds() {
		t.Fatalf("old lifetime not capped: %d", ttl)
	}
	seed(0)
	if _, err := GetAndRenew[string](ctx, key, lifetime, interval, opts...); !errors.Is(err, ErrMiss) {
		t.Fatalf("permanent key accepted: %v", err)
	}
	if ttl := remaining(); ttl != -1 {
		t.Fatalf("permanent key modified: %d", ttl)
	}
	seed(time.Millisecond)
	deadline := time.Now().Add(time.Second)
	for remaining() != -2 {
		if time.Now().After(deadline) {
			t.Fatal("key did not expire")
		}
		time.Sleep(time.Millisecond)
	}
	assertMissing()

	// Concurrent renewals may succeed before logout, but cannot recreate a
	// deleted key. Exactly one logout can consume the identity.
	seed(lifetime-2*interval)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var consumed atomic.Int32
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			if i%8 == 0 {
				v, err := Pull[string](ctx, key, opts...)
				if err == nil && v == "identity" {
					consumed.Add(1)
				} else if !errors.Is(err, ErrMiss) {
					t.Errorf("logout = %q, %v", v, err)
				}
				return
			}
			v, err := GetAndRenew[string](ctx, key, lifetime, interval, opts...)
			if err != nil && !errors.Is(err, ErrMiss) || err == nil && v != "identity" {
				t.Errorf("renew = %q, %v", v, err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if consumed.Load() != 1 {
		t.Fatalf("successful logouts = %d", consumed.Load())
	}
	assertMissing()
}
