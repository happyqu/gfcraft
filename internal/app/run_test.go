package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/schedule"
	"github.com/happyqu/gfcraft/schedule/task"
)

func TestInvalidApplicationModeFailsBeforeStartup(t *testing.T) {
	if err := Run(context.Background(), "unknown"); err == nil || !strings.Contains(err.Error(), "app.mode") {
		t.Fatalf("invalid mode accepted: %v", err)
	}
}

func TestHTTPModeDoesNotRequireScheduleDependencies(t *testing.T) {
	// GoFrame caches the default HTTP server globally, including its old port.
	// A fresh process keeps repeated runs independent after server shutdown.
	const childEnv = "GOADMIN_HTTP_MODE_TEST_CHILD"
	if os.Getenv(childEnv) != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, executable,
			"-test.run=^TestHTTPModeDoesNotRequireScheduleDependencies$",
			"-test.count=1", "-test.timeout=10s")
		command.Env = append(os.Environ(), childEnv+"=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("HTTP mode subprocess failed: %v\n%s", err, output)
		}
		return
	}

	businessModules = moduleCatalog{{Key: "disabled-fixture", Disabled: true}}
	g.Server().BindHandler("/schedule-test", func(r *ghttp.Request) {
		r.Response.Write("OK")
	})
	adapter, err := gcfg.NewAdapterContent(`
server:
  address: "127.0.0.1:0"
  dumpRouterMap: false
  healthEnabled: false
app:
  timezone: "Asia/Shanghai"
  shutdownTimeout: 2
session:
  driver: "redis"
schedule:
  enabled: true
redis:
  default:
    address: "127.0.0.1:1"
  session:
    address: "127.0.0.1:1"
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, "http") }()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for g.Server().GetListenedPort() <= 0 {
		select {
		case err := <-done:
			t.Fatalf("HTTP startup failed: %v", err)
		case <-deadline.C:
			t.Fatal("HTTP startup timed out")
		case <-ticker.C:
		}
	}
	client := &http.Client{Timeout: time.Second}
	res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/schedule-test", g.Server().GetListenedPort()))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil || res.StatusCode != http.StatusOK || string(body) != "OK" {
		t.Fatalf("HTTP response=%s err=%v", body, err)
	}
	for _, path := range []string{
		"/api/disabled-fixture/list",
		"/admin/disabled-fixture/schema",
		// server.healthEnabled=false 时不注册探针路由。
		"/healthz",
		"/readyz",
	} {
		res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", g.Server().GetListenedPort(), path))
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("%s: got HTTP %d, want 404", path, res.StatusCode)
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("HTTP shutdown failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP shutdown timed out")
	}
}

// Run one mode per go test process against an empty disposable database and Redis.
func TestApplicationModeIntegration(t *testing.T) {
	mode := os.Getenv("GOADMIN_STARTUP_TEST_MODE")
	if mode == "" {
		t.Skip("set GOADMIN_STARTUP_TEST_MODE, GOADMIN_STARTUP_TEST_DSN and GOADMIN_STARTUP_TEST_REDIS")
	}
	if mode != "all" && mode != "schedule" && mode != "rollback" {
		t.Fatal("test mode must be all, schedule or rollback")
	}
	link, redisAddr := os.Getenv("GOADMIN_STARTUP_TEST_DSN"), os.Getenv("GOADMIN_STARTUP_TEST_REDIS")
	if link == "" || redisAddr == "" {
		t.Fatal("isolated MySQL and Redis settings required")
	}
	driver := "redis"
	if mode != "all" {
		driver = "invalid"
	} // Schedule-only must never initialize HTTP sessions.
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`
server:
  address: "127.0.0.1:0"
  dumpRouterMap: false
app:
  timezone: "Asia/Shanghai"
  shutdownTimeout: 2
session:
  driver: %q
  connection: "default"
schedule:
  enabled: true
`, driver))
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	defer g.Cfg().SetAdapter(previous)
	if err := gdb.SetConfig(gdb.Config{"default": {{Link: link}}}); err != nil {
		t.Fatal(err)
	}
	gredis.SetConfig(&gredis.Config{Address: redisAddr, Protocol: 2})
	setupCtx, stopSetup := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopSetup()
	if tables, err := g.DB().Tables(setupCtx); err != nil || len(tables) != 0 {
		t.Fatalf("database must be empty: %v %v", tables, err)
	}
	db, err := g.DB().Master()
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.Migrate(setupCtx, db); err != nil {
		t.Fatal(err)
	}
	schedule.RegisterAll(KnownTasks())
	if err := schedule.SyncKnownTasks(setupCtx); err != nil {
		t.Fatal(err)
	}
	// Disable real business handlers during the lifecycle test.
	if _, err := g.DB().Model("sys_schedule_task").Ctx(setupCtx).WhereGT("id", 0).Data(g.Map{"enabled": 0}).Update(); err != nil {
		t.Fatal(err)
	}
	ran := make(chan struct{}, 1)
	wait := 2 * time.Second
	if mode == "schedule" {
		wait = 5 * time.Second
		schedule.Register(task.New("test.clock", "Clock fixture", func(context.Context) error {
			ran <- struct{}{}
			return nil
		}).Cron("* * * * * *").Mode(schedule.ModeOnce).Build())
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	if mode == "rollback" {
		if err := Run(ctx, "all"); err == nil || !strings.Contains(err.Error(), "session.driver") {
			t.Fatalf("HTTP failure was not propagated: %v", err)
		}
		if err := schedule.RunNow(context.Background(), "system.menu-sync"); err == nil {
			t.Fatal("scheduler still accepts work after HTTP startup failed")
		}
		return
	}
	done := make(chan error, 1)
	go func() { done <- Run(ctx, mode) }()
	if mode == "all" {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for g.Server().GetListenedPort() <= 0 {
			select {
			case err := <-done:
				t.Fatalf("combined startup failed: %v", err)
			case <-ctx.Done():
				t.Fatal("combined HTTP startup timed out")
			case <-ticker.C:
			}
		}
		res, err := (&http.Client{Timeout: time.Second}).Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", g.Server().GetListenedPort()))
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("HTTP status=%d", res.StatusCode)
		}
	}
	if mode == "schedule" {
		select {
		case <-ran:
			cancel()
		case err := <-done:
			t.Fatalf("scheduler stopped before executing the clock fixture: %v", err)
		case <-ctx.Done():
			t.Fatal("scheduler did not execute the clock fixture")
		}
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("mode %s lifecycle failed: %v", mode, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("mode shutdown timed out")
	}
}

// TestAllModeStartsHTTPWhenSchedulerDisabled 覆盖 schedule.enabled=false 时
// all 模式仍应提供 HTTP：关闭执行器不应连带停掉管理后台。
func TestAllModeStartsHTTPWhenSchedulerDisabled(t *testing.T) {
	// GoFrame 的默认 HTTP 服务是进程级单例，串行化避免端口互相干扰。
	const childEnv = "GOADMIN_ALL_MODE_DISABLED_TEST_CHILD"
	if os.Getenv(childEnv) != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, executable,
			"-test.run=^TestAllModeStartsHTTPWhenSchedulerDisabled$",
			"-test.count=1", "-test.timeout=10s")
		command.Env = append(os.Environ(), childEnv+"=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("all-mode subprocess failed: %v\n%s", err, output)
		}
		return
	}

	adapter, err := gcfg.NewAdapterContent(`
server:
  address: "127.0.0.1:0"
  dumpRouterMap: false
app:
  timezone: "Asia/Shanghai"
  shutdownTimeout: 9
session:
  driver: "redis"
schedule:
  enabled: false
redis:
  default:
    address: "127.0.0.1:1"
  session:
    address: "127.0.0.1:1"
`)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, "all") }()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for g.Server().GetListenedPort() <= 0 {
		select {
		case err := <-done:
			t.Fatalf("all mode should still serve HTTP when scheduler is disabled: %v", err)
		case <-deadline.C:
			t.Fatal("all mode HTTP startup timed out")
		case <-ticker.C:
		}
	}
	res, err := (&http.Client{Timeout: time.Second}).Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", g.Server().GetListenedPort()))
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("HTTP status=%d", res.StatusCode)
	}
	// app.shutdownTimeout 必须真正落到 GoFrame 的排空时限上，
	// 否则改配置只影响外层等待，在途请求仍会被默认的 2 秒切断。
	// 这里期望 9 秒，与框架默认值 2 秒有区分度。
	if got, want := g.Server().GetGracefulTimeout(), 9; got != want {
		t.Fatalf("graceful timeout = %d, want %d (from app.shutdownTimeout)", got, want)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("all mode shutdown failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("all mode shutdown timed out")
	}
}

// withConfig 用内存配置替换全局配置，并在用例结束后还原。
func withConfig(t *testing.T, content string) {
	t.Helper()
	adapter, err := gcfg.NewAdapterContent(content)
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
}

func TestShutdownTimeoutFallsBackForInvalidValues(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    time.Duration
	}{
		{name: "configured", content: "app:\n  shutdownTimeout: 7\n", want: 7 * time.Second},
		{name: "missing", content: "app:\n  timezone: Asia/Shanghai\n", want: 30 * time.Second},
		{name: "zero", content: "app:\n  shutdownTimeout: 0\n", want: 30 * time.Second},
		{name: "negative", content: "app:\n  shutdownTimeout: -5\n", want: 30 * time.Second},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			withConfig(t, testCase.content)
			ctx := context.Background()
			if got := shutdownTimeout(ctx); got != testCase.want {
				t.Fatalf("shutdownTimeout = %v, want %v", got, testCase.want)
			}
			if got := shutdownWait(ctx); got <= testCase.want {
				t.Fatalf("shutdownWait = %v, want greater than %v", got, testCase.want)
			}
		})
	}
}

func TestScheduleEnabledDefaultsToTrue(t *testing.T) {
	withConfig(t, "app:\n  timezone: Asia/Shanghai\n")
	if !scheduleEnabled(context.Background()) {
		t.Fatal("schedule.enabled default should allow the executor")
	}
	withConfig(t, "schedule:\n  enabled: false\n")
	if scheduleEnabled(context.Background()) {
		t.Fatal("schedule.enabled=false should disable the executor")
	}
}

// TestProcessContextCancelsOnDone 确认清理路径不会遗留信号处理。
func TestProcessContextCancelsOnDone(t *testing.T) {
	ctx, cancel := processContext(context.Background())
	select {
	case <-ctx.Done():
		t.Fatal("process context cancelled before any signal")
	default:
	}
	cancel()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("process context was not cancelled by cancel()")
	}
	// 幂等：重复调用不应 panic 或阻塞。
	cancel()
}
