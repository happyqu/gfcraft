package logservice

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfpool"
	"github.com/gogf/gf/v2/os/glog"
)

func TestBusinessLog(t *testing.T) {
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
	r := &ghttp.Request{Request: httptest.NewRequest("POST", "/pay?token=secret", nil)}
	info.Info(r.Context(), "paid")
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
	for _, part := range []string{"paid", "retry", "method=POST", "path=/pay", "192.0.2.1"} {
		if !strings.Contains(string(data), part) {
			t.Errorf("missing %q in %s", part, data)
		}
	}
	if strings.Contains(string(data), "secret") || strings.Contains(string(data), "filtered") {
		t.Fatalf("unexpected content: %s", data)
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
