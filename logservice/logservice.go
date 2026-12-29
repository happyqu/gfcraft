// Package logservice 按业务名称将日志写入 GoFrame 配置的日志目录。
package logservice

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/happyqu/gfcraft/internal/webcontext"
)

var validName = regexp.MustCompile(`^[\p{L}\p{N}_-][\p{L}\p{N}_.-]{0,63}$`)

// WithRequestBody 覆盖当前上下文的 Query 和 Body 记录开关。开启时不自动脱敏。
func WithRequestBody(ctx context.Context, enabled bool) context.Context {
	return webcontext.WithRequestBody(ctx, enabled)
}

// Default 沿用全局日志配置，有 HTTP 请求时附加请求上下文。
func Default() *glog.Logger {
	return withRequestContext(g.Log())
}

// GetLogger 返回独立的业务日志器。默认最低等级为 info，不能放宽全局等级限制。
// name 使用固定业务名，如 payment，不要使用订单号等动态值。
func GetLogger(name string, minLevel ...string) *glog.Logger {
	level := "info"
	if len(minLevel) > 0 {
		level = minLevel[0]
	}
	return newLogger(g.Log(), name, level)
}

func newLogger(base *glog.Logger, name, level string) *glog.Logger {
	name = strings.TrimSpace(name)
	if !validName.MatchString(name) {
		name = "app"
	}
	globalLevel := base.GetLevel()
	// Clone 共享滚动初始化状态。按业务名使用独立实例，避免仅首个文件模板触发清理。
	if cfg := base.GetConfig(); cfg.Path != "" && (cfg.RotateExpire > 0 || cfg.RotateSize > 0) {
		base = g.Log("business-" + name)
	}
	logger := withRequestContext(base)
	logger.SetFile(name + "-{Y-m-d}.log")
	if err := logger.SetLevelStr(strings.TrimSpace(level)); err != nil {
		_ = logger.SetLevelStr("info")
	}
	logger.SetLevel(logger.GetLevel() & base.GetLevel() & globalLevel)
	return logger
}

func withRequestContext(base *glog.Logger) *glog.Logger {
	logger := base.Clone()
	keys := base.GetCtxKeys()
	logger.SetCtxKeys(append(keys[:len(keys):len(keys)], webcontext.LogKey{})...)
	handlers := base.GetConfig().Handlers
	if len(handlers) == 0 && glog.GetDefaultHandler() != nil {
		handlers = []glog.Handler{glog.GetDefaultHandler()}
	}
	logger.SetHandlers(append([]glog.Handler{requestContext}, handlers...)...)
	return logger
}

func requestContext(ctx context.Context, in *glog.HandlerInput) {
	if ctx != nil && in.Level&(glog.LEVEL_ERRO|glog.LEVEL_CRIT|glog.LEVEL_PANI|glog.LEVEL_FATA) != 0 {
		fields := webcontext.Fields(ctx, in.IsAsync, false)
		if fields != "" {
			// GoFrame 已在异步入队前把请求快照追加到了上下文末尾。
			if prefix, ok := strings.CutSuffix(in.CtxStr, fields); ok {
				in.CtxStr = strings.TrimSuffix(prefix, ", ")
			}
			in.Values = append(in.Values[:len(in.Values):len(in.Values)], formatRequest(fields))
		}
	} else if ctx != nil {
		in.Content += webcontext.Fields(ctx, in.IsAsync, in.Logger.GetConfig().HeaderPrint)
	}
	in.Next(ctx)
}

func formatRequest(fields string) string {
	var out strings.Builder
	out.Grow(len(fields) + 32)
	out.WriteString("\nRequest:")
	for field := range strings.SplitSeq(fields, "\t") {
		out.WriteString("\n  ")
		out.WriteString(field)
	}
	return out.String()
}

// Write 用于运行时决定日志等级的场景。未知等级返回错误，不触发 panic 或退出进程。
func Write(ctx context.Context, name, level string, values ...any) error {
	logger := GetLogger(name, "debug")
	logger.SetStackSkip(logger.GetConfig().StSkip + 1)
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug", "debu":
		logger.Debug(ctx, values...)
	case "info":
		logger.Info(ctx, values...)
	case "notice", "noti":
		logger.Notice(ctx, values...)
	case "warn", "warning":
		logger.Warning(ctx, values...)
	case "error", "erro":
		logger.Error(ctx, values...)
	case "critical", "crit":
		logger.Critical(ctx, values...)
	default:
		return fmt.Errorf("未知日志等级 %q", level)
	}
	return nil
}
