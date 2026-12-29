// Package webcontext 在请求生命周期内保存日志需要的只读信息。
package webcontext

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/config"
)

// LogKey 由 GoFrame 在日志通过等级过滤后、进入异步队列前读取。
type LogKey struct{}

// Capture 只注册请求级缓存，不解析请求内容。
func Capture(ctx context.Context) ghttp.HandlerFunc {
	maxSize := bodyLimit(ctx)
	limit := defaultLimit(ctx, maxSize)
	return func(r *ghttp.Request) {
		cache := &requestFields{request: r, bodyLimit: maxSize, limit: limit}
		r.SetCtx(context.WithValue(r.Context(), LogKey{}, cache))
		defer cache.release()
		r.Middleware.Next()
	}
}

type requestFields struct {
	mu        sync.Mutex
	request   *ghttp.Request
	bodyLimit int
	alternate *requestFields
	parent    *requestFields
	limit     int
	text      string
}

func (f *requestFields) String() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.request != nil && f.text == "" {
		f.text = snapshot(f.request, f.limit)
	}
	return f.text
}

func (f *requestFields) release() {
	f.mu.Lock()
	f.request = nil
	if f.alternate != nil {
		f.alternate.release()
	}
	f.mu.Unlock()
}

// WithRequestBody 按需建立另一种快照，反复切换时复用同一请求的两份缓存。
func WithRequestBody(ctx context.Context, enabled bool) context.Context {
	cache, ok := ctx.Value(LogKey{}).(*requestFields)
	if !ok {
		r := ghttp.RequestFromCtx(ctx)
		if r == nil {
			return ctx
		}
		cache = &requestFields{request: r, bodyLimit: bodyLimit(ctx)}
		if enabled {
			cache.limit = cache.bodyLimit
		}
		return context.WithValue(ctx, LogKey{}, cache)
	}
	if (cache.limit > 0) == enabled {
		return ctx
	}
	if cache.parent != nil {
		return context.WithValue(ctx, LogKey{}, cache.parent)
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.bodyLimit <= 0 || cache.request == nil {
		return ctx
	}
	if cache.alternate == nil {
		cache.alternate = &requestFields{request: cache.request, parent: cache}
		if enabled {
			cache.alternate.limit = cache.bodyLimit
		}
	}
	return context.WithValue(ctx, LogKey{}, cache.alternate)
}

func defaultLimit(ctx context.Context, maxSize int) int {
	enabled, err := g.Cfg().Get(ctx, "logger.requestBody", false)
	if err != nil || !enabled.Bool() {
		return 0
	}
	return maxSize
}

func bodyLimit(ctx context.Context) int {
	size, err := g.Cfg().Get(ctx, "logger.requestBodyMaxSize", 16384)
	if err != nil {
		return 0
	}
	return min(size.Int(), maxInput)
}

func snapshot(r *ghttp.Request, limit int) string {
	var out strings.Builder
	fmt.Fprintf(&out, "method=%s path=%s\tip=%q host=%q", r.Method, r.URL.EscapedPath(), config.ClientIP(r), r.Host)
	if r.Router != nil && r.Router.Uri != "" {
		fmt.Fprintf(&out, "\troute=%q", r.Router.Uri)
	}
	if id := r.Header.Get("X-Request-ID"); id != "" {
		fmt.Fprintf(&out, "\trequest_id=%.128q", id)
	}
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Host != "" && (ref.Scheme == "http" || ref.Scheme == "https") {
		fmt.Fprintf(&out, "\treferer=%.512q", ref.Scheme+"://"+ref.Host+ref.EscapedPath())
	}
	if ua := r.UserAgent(); ua != "" {
		fmt.Fprintf(&out, "\tuser_agent=%.512q", ua)
	}
	if limit > 0 {
		if raw := r.URL.RawQuery; raw != "" {
			out.WriteString("\tquery=" + rawText(raw, limit))
		}
		if body := bodyData(r, limit); body != "" {
			out.WriteString("\tbody=" + body)
		}
	}
	return out.String()
}

// Fields 兼容关闭日志头或未挂载 Capture 的调用。
func Fields(ctx context.Context, async, header bool) string {
	if cache, ok := ctx.Value(LogKey{}).(*requestFields); ok {
		if header {
			return ""
		}
		return cache.String()
	}
	if !async {
		if r := ghttp.RequestFromCtx(ctx); r != nil {
			return snapshot(r, defaultLimit(ctx, bodyLimit(ctx)))
		}
	}
	return ""
}
