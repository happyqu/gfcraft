package logservice

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gfpool"
	"github.com/gogf/gf/v2/os/glog"
)

func TestNativeRotation(t *testing.T) {
	data, err := os.ReadFile("../manifest/config/config.local.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := gcfg.NewAdapterContent(string(data))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := cfg.Get(t.Context(), "logger")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	logger := g.Log()
	business := g.Log("business-payment")
	options := settings.(map[string]any)
	options["path"] = dir
	for _, instance := range []*glog.Logger{logger, business} {
		original := instance.GetConfig()
		t.Cleanup(func() { _ = instance.SetConfig(original) })
		if err := instance.SetConfig(glog.DefaultConfig()); err != nil {
			t.Fatal(err)
		}
		if err := instance.SetConfigWithMap(options); err != nil {
			t.Fatal(err)
		}
		// 触发 GoFrame 首次写入的滚动检查，不在临时目录留下写入句柄。
		instance.SetHandlers(func(context.Context, *glog.HandlerInput) {})
	}
	for _, name := range []string{"app-2025-01-01.log", "payment-2025-01-01.log", "app-recent.log", "keep.txt"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		age := 169 * time.Hour
		if name == "app-recent.log" {
			age = 167 * time.Hour
		}
		stamp := time.Now().Add(-age)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	logger.Info(t.Context(), "startup")
	GetLogger("payment").Info(t.Context(), "payment")
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 || files[0].Name() != "app-recent.log" || files[1].Name() != "keep.txt" {
		t.Fatalf("unexpected files after rotation: %v, %v", files, err)
	}
}

func TestDefaultLogConfigAndContext(t *testing.T) {
	base := glog.New()
	base.SetFile("custom.log")
	base.SetLevel(glog.LEVEL_ERRO)
	var output bytes.Buffer
	base.SetWriter(&output)
	base.SetStdoutPrint(false)
	logger := withRequestContext(base)
	if logger.GetConfig().File != "custom.log" || logger.GetLevel() != base.GetLevel() {
		t.Fatal("default log configuration changed")
	}
	r := &ghttp.Request{Request: httptest.NewRequest("PUT", "/items/3/inline", nil)}
	logger.Error(r.Context(), "failed")
	msg, details, found := strings.Cut(output.String(), "\nRequest:\n  method=PUT path=/items/3/inline\n  ip=")
	if !found || !strings.HasSuffix(strings.TrimSpace(msg), "failed") || !strings.Contains(details, "Stack:") {
		t.Fatal(output.String())
	}
}

func BenchmarkFormatRequest(b *testing.B) {
	fields := "method=PUT path=/admin/banner/type/3/inline\tip=localhost host=localhost:8000\troute=/admin/banner/type/{id}/inline\treferer=http://localhost:5173/banner/type\tuser_agent=" + strings.Repeat("a", 150)
	b.ReportAllocs()
	for b.Loop() {
		formatRequest(fields)
	}
}

func TestBusinessLog(t *testing.T) {
	cfg := g.Cfg()
	previous := cfg.GetAdapter()
	t.Cleanup(func() { cfg.SetAdapter(previous) })
	adapter, err := gcfg.NewAdapterContent(`{"logger":{"requestBody":true,"requestBodyMaxSize":16384}}`)
	if err != nil {
		t.Fatal(err)
	}
	cfg.SetAdapter(adapter)
	base := glog.New()
	base.SetStdoutPrint(false)
	dir := t.TempDir()
	if err := base.SetPath(dir); err != nil {
		t.Fatal(err)
	}
	original := base.GetConfig()
	info := newLogger(base, "payment", "info")
	warn := newLogger(base, "payment", "warn")
	warn.Info(t.Context(), "filtered")
	r := &ghttp.Request{Request: httptest.NewRequest("POST", "/pay?source=test", strings.NewReader(`{"amount":12,"password":"example"}`))}
	r.Header.Set("Content-Type", "application/json")
	r.Router = &ghttp.Router{Uri: "/pay"}
	r.Header.Set("X-Forwarded-For", "198.51.100.7")
	r.Header.Set("User-Agent", "test-client")
	r.Header.Set("X-Request-ID", "request-123")
	r.Header.Set("Referer", "https://user:secret@example.org/cart?key=secret#secret")
	r.Header.Set("Authorization", "Bearer secret")
	r.Header.Set("Cookie", "session=secret")
	info.Info(WithRequestBody(r.Context(), false), "before")
	info.Info(r.Context(), "paid")
	info.Info(WithRequestBody(r.Context(), false), "after")
	warn.Warning(t.Context(), "retry")

	path := filepath.Join(dir, "payment-"+time.Now().Format(time.DateOnly)+".log")
	// GoFrame 会复用文件句柄，Windows 清理临时目录前需主动释放。
	t.Cleanup(func() {
		if file := gfpool.Get(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666, time.Minute); file != nil {
			_ = file.Close(true)
		}
	})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"paid", "retry", "method=POST", "path=/pay", "192.0.2.1",
		`host="example.com"`, `route="/pay"`, `user_agent="test-client"`, `body={"amount":12,"password":"example"}`,
		`request_id="request-123"`, `referer="https://example.org/cart"`} {
		if !strings.Contains(string(data), part) {
			t.Errorf("missing %q in %s", part, data)
		}
	}
	if strings.Contains(string(data), "secret") || strings.Contains(string(data), "filtered") {
		t.Fatalf("unexpected content: %s", data)
	}
	if bytes.Count(data, []byte("body=")) != 1 || bytes.Count(data, []byte("query=")) != 1 {
		t.Fatalf("request data must only appear on the opted-in log: %s", data)
	}
	if base.GetConfig().File != original.File || base.GetLevel() != original.Level || len(base.GetConfig().Handlers) != 0 {
		t.Fatal("base logger changed")
	}
}

func TestFallbackAndGlobalLevel(t *testing.T) {
	base := glog.New()
	base.SetLevel(glog.LEVEL_PROD)
	for _, name := range []string{"", "../order", `..\order`, "{Y}", "C:pay"} {
		logger := newLogger(base, name, "debug")
		if logger.GetConfig().File != "app-{Y-m-d}.log" || logger.GetLevel()&glog.LEVEL_INFO != 0 {
			t.Fatalf("unexpected configuration for %q", name)
		}
	}
}

func TestRotatingBusinessLoggerKeepsGlobalLevel(t *testing.T) {
	base := glog.New()
	cfg := base.GetConfig()
	cfg.Path = t.TempDir()
	cfg.RotateExpire = time.Hour
	cfg.Level = glog.LEVEL_PROD
	if err := base.SetConfig(cfg); err != nil {
		t.Fatal(err)
	}
	const name = "rotation-level-test"
	named := g.Log("business-" + name)
	original := named.GetConfig()
	t.Cleanup(func() { _ = named.SetConfig(original) })
	named.SetLevel(glog.LEVEL_ALL)
	level := newLogger(base, name, "debug").GetLevel()
	if level&glog.LEVEL_INFO != 0 || level&glog.LEVEL_ERRO == 0 {
		t.Fatalf("rotating business logger exceeded global level: %v", level)
	}
}

func TestWrite(t *testing.T) {
	base := g.Log()
	original := base.GetConfig()
	t.Cleanup(func() { _ = base.SetConfig(original) })
	var out bytes.Buffer
	config := glog.DefaultConfig()
	config.Writer = &out
	config.StdoutPrint = false
	if err := base.SetConfig(config); err != nil {
		t.Fatal(err)
	}
	for _, level := range []string{"debug", "info", "notice", "warning", "error", "critical"} {
		out.Reset()
		if err := Write(t.Context(), "orders", level, "order event"); err != nil || !strings.Contains(out.String(), "order event") {
			t.Fatalf("%s: %v, %s", level, err, out.String())
		}
	}
	if err := Write(t.Context(), "orders", "unknown", "event"); err == nil {
		t.Fatal("unknown level accepted")
	}
}
