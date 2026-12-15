package redislock

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
)

// Set REDISLOCK_TEST_REDIS_ADDR to an isolated Redis instance to run these regressions.
func testRedis(t *testing.T) (*gredis.Redis, string) {
	t.Helper()
	address := os.Getenv("REDISLOCK_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set REDISLOCK_TEST_REDIS_ADDR to run Redis integration tests")
	}
	client, err := gredis.New(&gredis.Config{Address: address, Protocol: 2})
	if err != nil {
		t.Fatal(err)
	}
	key := "redislock-test:" + t.Name() + ":" + time.Now().Format("150405.000000000")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := client.Do(ctx, "DEL", key); err != nil {
			t.Error(err)
		}
		_ = client.Close(ctx)
	})
	return client, key
}

func TestWithLockPanicReleasesLease(t *testing.T) {
	for _, autoRenew := range []bool{false, true} {
		name := "manual"
		if autoRenew {
			name = "auto-renew"
		}
		t.Run(name, func(t *testing.T) {
			client, key := testRedis(t)
			opts := []Option{WithRedis(client)}
			if autoRenew {
				opts = append(opts, AutoRenew())
			}
			var leaseCtx context.Context
			panicValue := errors.New("callback panic")
			func() {
				defer func() {
					if got := recover(); got != panicValue {
						t.Errorf("panic = %v; want %v", got, panicValue)
					}
				}()
				_ = WithLock(context.Background(), key, time.Second, func(ctx context.Context) error {
					leaseCtx = ctx
					panic(panicValue)
				}, opts...)
			}()
			if leaseCtx == nil || leaseCtx.Err() != context.Canceled {
				t.Fatal("panicking callback did not cancel its lease context")
			}
			lease, err := Lock(context.Background(), key, time.Second, WithRedis(client))
			if err != nil {
				t.Fatalf("reacquire immediately after panic: %v", err)
			}
			if err := lease.Release(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAutoRenewFollowsExtend(t *testing.T) {
	for _, test := range []struct {
		name                   string
		initial, updated, wait time.Duration
	}{
		{"longer", 200 * time.Millisecond, 2 * time.Second, 300 * time.Millisecond},
		{"shorter", 2 * time.Second, 200 * time.Millisecond, 600 * time.Millisecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, key := testRedis(t)
			lease, err := Lock(context.Background(), key, test.initial, WithRedis(client), AutoRenew())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := lease.Release(); err != nil {
					t.Error(err)
				}
			})
			if err := lease.Extend(test.updated); err != nil {
				t.Fatal(err)
			}
			// Cross either the original renewal interval or the shortened expiration.
			time.Sleep(test.wait)
			valid, err := lease.Valid()
			if err != nil || !valid {
				t.Fatalf("lease after TTL update: valid=%v, err=%v", valid, err)
			}
			pttl, err := client.Do(context.Background(), "PTTL", key)
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "longer" && pttl.Int64() < 1000 {
				t.Fatalf("updated TTL was overwritten: %dms remaining", pttl.Int64())
			}
			if err := lease.RenewError(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConcurrentExtendAndRelease(t *testing.T) {
	client, key := testRedis(t)
	lease, err := Lock(context.Background(), key, time.Second, WithRedis(client), AutoRenew())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Release() })
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 10; j++ {
				if err := lease.Extend(time.Duration(400+j*20) * time.Millisecond); err != nil && !errors.Is(err, ErrNotHeld) {
					t.Error(err)
				}
			}
		}()
	}
	close(start)
	if err := lease.Release(); err != nil {
		t.Error(err)
	}
	wg.Wait()
	if err := lease.Extend(time.Second); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("Extend after Release = %v", err)
	}
	if err := lease.RenewError(); err != nil {
		t.Fatalf("normal Release recorded a renewal failure: %v", err)
	}
}

func TestWithLockErrorPrecedence(t *testing.T) {
	for _, test := range []struct {
		name      string
		callback  error
		deleteKey bool
		want      error
	}{
		{name: "success"},
		{name: "release error after successful callback", deleteKey: true},
		{name: "callback error", callback: context.Canceled, want: context.Canceled},
		{name: "callback error wins", callback: context.Canceled, deleteKey: true, want: context.Canceled},
	} {
		t.Run(test.name, func(t *testing.T) {
			client, key := testRedis(t)
			err := WithLock(context.Background(), key, time.Second, func(ctx context.Context) error {
				if test.deleteKey {
					if _, err := client.Do(ctx, "DEL", key); err != nil {
						t.Fatal(err)
					}
				}
				return test.callback
			}, WithRedis(client), AutoRenew())
			if !errors.Is(err, test.want) {
				t.Fatalf("WithLock = %v; want %v", err, test.want)
			}
		})
	}
}

func TestWithLockNilContextReleaseError(t *testing.T) {
	client, key := testRedis(t)
	err := WithLock(nil, key, time.Second, func(ctx context.Context) error {
		_, err := client.Do(ctx, "DEL", key)
		return err
	}, WithRedis(client))
	if err != nil {
		t.Fatalf("successful callback should not return a release error: %v", err)
	}
}
