package credential

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// TestCredentialLifecycleRedis exercises the actual token API using an isolated
// Redis group and namespace. Never point CACHE_TEST_REDIS_ADDR at production.
func TestCredentialLifecycleRedis(t *testing.T) {
	address := os.Getenv("CACHE_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("set CACHE_TEST_REDIS_ADDR to run Redis integration tests")
	}

	group := fmt.Sprintf("credential-test-%d", time.Now().UnixNano())
	cfg := g.Cfg()
	previous := cfg.GetAdapter()
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(
		`{"app":{"env":"test"},"redis":{"prefix":%q},"session":{"connection":%q,"lifetime":86400}}`,
		group, group,
	))
	if err != nil {
		t.Fatal(err)
	}
	cfg.SetAdapter(adapter)
	t.Cleanup(func() { cfg.SetAdapter(previous) })
	gredis.SetConfig(&gredis.Config{Address: address, Protocol: 2}, group)
	t.Cleanup(func() { gredis.RemoveConfig(group) })
	client := g.Redis(group)
	t.Cleanup(func() { _ = client.Close(context.Background()) })

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	want := Identity{UserID: 17, Username: "admin", PasswordVersion: "version"}
	const lifetime = 2 * time.Hour
	prefix := config.RedisPrefix(ctx, "admin-token-v2")
	issue := func() (string, string) {
		t.Helper()
		token, err := Issue(ctx, want)
		if err != nil {
			t.Fatal(err)
		}
		key := prefix + hashutil.SHA256(token)
		t.Cleanup(func() { _, _ = client.Do(context.Background(), "DEL", key) })
		if len(token) != 64 {
			t.Fatal("unexpected issued token length")
		}
		return token, key
	}
	remaining := func(key string) int64 {
		t.Helper()
		v, err := client.Do(ctx, "PTTL", key)
		if err != nil {
			t.Fatal(err)
		}
		return v.Int64()
	}
	assertFresh := func(key string) {
		t.Helper()
		if ttl := remaining(key); ttl <= (lifetime-5*time.Second).Milliseconds() || ttl > lifetime.Milliseconds() {
			t.Fatalf("expected two-hour token TTL, got %d ms", ttl)
		}
	}
	lookup := func(token string) {
		t.Helper()
		if got, err := Lookup(ctx, token); err != nil || got != want {
			t.Fatalf("lookup identity = %+v, %v", got, err)
		}
	}
	expire := func(key string, ttl time.Duration) {
		t.Helper()
		v, err := client.Do(ctx, "PEXPIRE", key, ttl.Milliseconds())
		if err != nil || v.Int() != 1 {
			t.Fatalf("expire fixture: %v, %v", v, err)
		}
	}

	token, key := issue()
	other, otherKey := issue()
	if token == other {
		t.Fatal("distinct logins issued identical tokens")
	}
	assertFresh(key)
	assertFresh(otherKey)

	// Issuance respects the independent two-hour default even though the
	// business Session lifetime is 24 hours. Fresh reads do not write TTL.
	expire(key, lifetime-time.Minute)
	before := remaining(key)
	lookup(token)
	if after := remaining(key); after > before {
		t.Fatalf("fresh lookup unnecessarily renewed: %d -> %d", before, after)
	}
	expire(key, lifetime-10*time.Minute)
	lookup(token)
	assertFresh(key)

	// Logout is idempotent and affects only the presented token.
	if got, err := Revoke(ctx, token); err != nil || got != want {
		t.Fatalf("revoke identity = %+v, %v", got, err)
	}
	if got, err := Revoke(ctx, token); err != nil || got != (Identity{}) {
		t.Fatalf("repeated revoke = %+v, %v", got, err)
	}
	if _, err := Lookup(ctx, token); !errors.Is(err, ErrInvalid) {
		t.Fatalf("revoked token accepted: %v", err)
	}
	if ttl := remaining(key); ttl != -2 {
		t.Fatalf("revoked key resurrected: %d", ttl)
	}
	lookup(other)

	// A genuinely expired key cannot be renewed.
	expire(otherKey, time.Millisecond)
	deadline := time.Now().Add(time.Second)
	for remaining(otherKey) != -2 {
		if time.Now().After(deadline) {
			t.Fatal("fixture did not expire")
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := Lookup(ctx, other); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expired token accepted: %v", err)
	}
	if ttl := remaining(otherKey); ttl != -2 {
		t.Fatalf("expired key resurrected: %d", ttl)
	}
}
