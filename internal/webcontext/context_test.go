package webcontext

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
)

type observedBody struct {
	io.ReadCloser
	reads int
}

func (b *observedBody) Read(p []byte) (int, error) {
	b.reads++
	return b.ReadCloser.Read(p)
}

func TestLazyLogFields(t *testing.T) {
	for _, async := range []bool{false, true} {
		r := &ghttp.Request{Request: httptest.NewRequest("POST", "/orders", strings.NewReader(`{"id":42,"token":"private"}`))}
		r.Header.Set("Content-Type", "application/json")
		body := &observedBody{ReadCloser: r.Body}
		r.Body = body
		cache := &requestFields{request: r, limit: 16384}
		ctx := context.WithValue(r.Context(), LogKey{}, cache)
		logger := glog.New()
		logger.SetCtxKeys(LogKey{})
		logger.SetAsync(async)
		logger.SetDebug(false)
		got := make(chan string, 2)
		logger.SetHandlers(func(_ context.Context, in *glog.HandlerInput) { got <- in.CtxStr })
		logger.Debug(ctx, "filtered")
		if body.reads != 0 || cache.text != "" {
			t.Fatal("filtered log read request")
		}
		logger.Info(ctx, "first")
		reads := body.reads
		if reads == 0 || !strings.Contains(cache.text, `"id":42`) {
			t.Fatal("missing snapshot before dispatch", cache.text)
		}
		r.Host = "changed"
		logger.Info(ctx, "second")
		cache.release()
		if body.reads != reads {
			t.Fatal("body read again")
		}
		for range 2 {
			select {
			case fields := <-got:
				if fields != cache.text || !strings.Contains(fields, "private") || strings.Contains(fields, "changed") {
					t.Fatal(fields)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("log not dispatched")
			}
		}
	}
}

func TestSnapshot(t *testing.T) {
	r := &ghttp.Request{Request: httptest.NewRequest("GET", "/orders/42?token=secret", nil)}
	r.Router = &ghttp.Router{Uri: "/orders/:id"}
	r.Header.Set("User-Agent", "client\nsecond")
	cache := &requestFields{request: r, limit: 16384}
	ctx := context.WithValue(r.Context(), LogKey{}, cache)
	before := cache.String()
	cache.release()
	r.Request = nil
	for _, async := range []bool{false, true} {
		got := Fields(ctx, async, false)
		if got != before || !strings.Contains(got, `route="/orders/:id"`) ||
			!strings.Contains(got, "token=secret") || strings.Contains(got, "\n") {
			t.Fatal(got)
		}
		if got := Fields(t.Context(), async, false); got != "" {
			t.Fatal(got)
		}
	}
}

func TestFieldsIndependentOfRoute(t *testing.T) {
	for _, path := range []string{"/admin/orders", "/api/orders", "/orders"} {
		r := &ghttp.Request{Request: httptest.NewRequest("GET", path, nil)}
		r.Header.Set("User-Agent", "test-browser")
		got := Fields(r.Context(), false, true)
		if !strings.Contains(got, "path="+path) || !strings.Contains(got, "test-browser") {
			t.Fatal(got)
		}
	}
}

func TestRequestBodyOverride(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		r := &ghttp.Request{Request: httptest.NewRequest("POST", "/orders?id=3", strings.NewReader(`{"item":42}`))}
		r.Header.Set("Content-Type", "application/json")
		cache := &requestFields{request: r, bodyLimit: 16384}
		if enabled {
			cache.limit = cache.bodyLimit
		}
		ctx := context.WithValue(r.Context(), LogKey{}, cache)
		other := WithRequestBody(ctx, !enabled)
		back := WithRequestBody(other, enabled)
		if back.Value(LogKey{}) != cache || WithRequestBody(ctx, !enabled).Value(LogKey{}) != other.Value(LogKey{}) {
			t.Fatal("request snapshots not reused")
		}
		check := func(c context.Context, want bool) {
			got := Fields(c, false, false)
			if strings.Contains(got, "query=id=3") != want || strings.Contains(got, "body=") != want {
				t.Fatal(got)
			}
		}
		check(ctx, enabled)
		check(other, !enabled)
		cache.release()
		check(back, enabled)
		check(other, !enabled)
	}
}
