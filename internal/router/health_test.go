package router

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
)

func TestRedisProbeTimesOutWhenServerDoesNotReply(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		// 接受并读取客户端请求，但不回复，模拟 Redis 卡在握手或命令读取。
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, _ = io.Copy(io.Discard, conn)
	}()
	previous, configured := gredis.GetConfig()
	gredis.SetConfig(&gredis.Config{Address: listener.Addr().String(), Protocol: 2})
	t.Cleanup(func() {
		if configured {
			gredis.SetConfig(previous)
		} else {
			gredis.RemoveConfig()
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()
	if err := checkRedis(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("probe error = %v, want context deadline", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("probe ignored context deadline: %v", elapsed)
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("probe left its connection open after timeout")
	}
}

// TestReadinessFailsWhenDependenciesUnavailable 确认依赖不可用时探测返回
// 未就绪状态，/readyz 才能据此返回 503 让负载均衡摘流。
func TestReadinessFailsWhenDependenciesUnavailable(t *testing.T) {
	// 指向必然连不上的地址，模拟数据库与 Redis 同时不可用。
	if err := gdb.SetConfig(gdb.Config{"default": {{Link: "mysql:root:root@tcp(127.0.0.1:1)/missing?charset=utf8mb4"}}}); err != nil {
		t.Fatal(err)
	}
	gredis.SetConfig(&gredis.Config{Address: "127.0.0.1:1", Protocol: 2})

	res, ok := checkDependencies(context.Background())
	if ok {
		t.Fatalf("dependencies should be reported unhealthy: %+v", res)
	}
	if res.Status != "degraded" {
		t.Fatalf("status = %q, want degraded", res.Status)
	}
	if res.Checks["mysql"] == "ok" {
		t.Fatalf("unreachable mysql reported as ok: %+v", res.Checks)
	}
	if res.Checks["redis"] == "ok" {
		t.Fatalf("unreachable redis reported as ok: %+v", res.Checks)
	}
}
