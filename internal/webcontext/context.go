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
	limit := bodyLimit(ctx)
	return func(r *ghttp.Request) {
		cache := &requestFields{request: r, limit: limit}
		r.SetCtx(context.WithValue(r.Context(), LogKey{}, cache))
		defer cache.release()
		r.Middleware.Next()
	}
}

type requestFields struct {
	mu      sync.Mutex
	request *ghttp.Request
	limit   int
	text    string
}

func (f *requestFields) String() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.request != nil {
		f.text = snapshot(f.request, f.limit)
		f.request = nil
	}
	return f.text
}

func (f *requestFields) release() {
	f.mu.Lock()
	f.request = nil
	f.mu.Unlock()
}

func bodyLimit(ctx context.Context) int {
	enabled, err := g.Cfg().Get(ctx, "logger.requestBody", false)
	if err != nil || !enabled.Bool() {
		return 0
	}
	size, err := g.Cfg().Get(ctx, "logger.requestBodyMaxSize", 16384)
	if err != nil {
		return 0
	}
	return min(size.Int(), maxInput)
}

func snapshot(r *ghttp.Request, limit int) string {
	var out strings.Builder
	fmt.Fprintf(&out, "method=%s path=%s ip=%q host=%q", r.Method, r.URL.EscapedPath(), config.ClientIP(r), r.Host)
	if r.Router != nil && r.Router.Uri != "" {
		fmt.Fprintf(&out, " route=%q", r.Router.Uri)
	}
	if id := r.Header.Get("X-Request-ID"); id != "" {
		fmt.Fprintf(&out, " request_id=%.128q", id)
	}
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Host != "" && (ref.Scheme == "http" || ref.Scheme == "https") {
		fmt.Fprintf(&out, " referer=%.512q", ref.Scheme+"://"+ref.Host+ref.EscapedPath())
	}
	if ua := r.UserAgent(); ua != "" {
		fmt.Fprintf(&out, " user_agent=%.512q", ua)
	}
	if limit > 0 {
		if raw := r.URL.RawQuery; raw != "" {
			out.WriteString(" query=" + rawText(raw, limit))
		}
		if body := bodyData(r, limit); body != "" {
			out.WriteString(" body=" + body)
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
			return snapshot(r, bodyLimit(ctx))
		}
	}
	return ""
}
