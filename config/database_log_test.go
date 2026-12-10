package config

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/glog"
)

// debugSilentLogger 返回一个输出到内存、便于断言的 logger：所有级别可用、无日志头。
func debugSilentLogger(t *testing.T) (*glog.Logger, *bytes.Buffer) {
	t.Helper()
	buffer := &bytes.Buffer{}
	logger := glog.NewWithWriter(buffer)
	logger.SetStdoutPrint(false)
	logger.SetHeaderPrint(false)
	logger.SetFlags(0)
	logger.SetLevel(glog.LEVEL_ALL)
	return logger, buffer
}

// 降噪日志器只丢弃 Debug 级别：调度轮询的 SQL 在 database.debug 打开时不再刷屏，
// 而全局 logger 与错误级别保持原样，真实故障不会被隐藏。
func TestQuietLoggerDropsOnlyDebugSQL(t *testing.T) {
	base, out := debugSilentLogger(t)
	ctx := context.Background()
	quiet := quietLogger(base)

	base.Debug(ctx, "SELECT 'business debug SQL'")
	if !strings.Contains(out.String(), "business debug SQL") {
		t.Fatalf("global logger must keep debug SQL, got %q", out.String())
	}
	if quiet.GetLevel()&glog.LEVEL_DEBU != 0 {
		t.Fatal("quiet logger still accepts debug SQL")
	}
	if base.GetLevel()&glog.LEVEL_DEBU == 0 {
		t.Fatal("quiet logger changed the global level")
	}

	out.Reset()
	quiet.Debug(ctx, "SELECT 'heartbeat poll'")
	if out.Len() != 0 {
		t.Fatalf("quiet logger leaked debug SQL: %q", out.String())
	}

	// 错误必须继续输出，否则降噪会掩盖数据库故障。
	quiet.Error(ctx, "lost connection to MySQL")
	if !strings.Contains(out.String(), "lost connection to MySQL") {
		t.Fatalf("quiet logger dropped an error: %q", out.String())
	}

	// 输出目标与原 logger 相同，格式也保持一致。
	out.Reset()
	base.Info(ctx, "shared sink")
	if !strings.Contains(out.String(), "shared sink") {
		t.Fatalf("quiet logger did not share the global sink: %q", out.String())
	}
}

// logger.level 设为 info 时，降噪日志器与之保持一致；Debug 关闭时它不再额外改变级别。
func TestQuietLoggerFollowsConfiguredLevel(t *testing.T) {
	base, _ := debugSilentLogger(t)
	base.SetLevel(glog.LEVEL_INFO | glog.LEVEL_NOTI | glog.LEVEL_WARN | glog.LEVEL_ERRO | glog.LEVEL_CRIT)

	quiet := quietLogger(base)
	if quiet.GetLevel()&glog.LEVEL_DEBU != 0 || quiet.GetLevel()&glog.LEVEL_INFO == 0 {
		t.Fatalf("quiet level = %d, want info without debug", quiet.GetLevel())
	}
}
