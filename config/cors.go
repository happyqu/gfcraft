package config

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

const corsMethods = "GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS"
const corsHeaders = "Content-Type, X-Token, X-Request-ID, Authorization, Accept"

// CORSMiddleware 默认不开启跨域。预检请求在进入登录鉴权前处理。
func CORSMiddleware(ctx context.Context) (ghttp.HandlerFunc, error) {
	value, err := g.Cfg().Get(ctx, "server.cors.allowedOrigins", []string{})
	if err != nil {
		return nil, err
	}
	origins, err := parseCORSOrigins(value.Strings())
	if err != nil || len(origins) == 0 {
		return nil, err
	}
	return func(r *ghttp.Request) {
		if status := applyCORS(r.Response.Header(), r.Request, origins); status != 0 {
			// 预检 204 不写入状态说明文本，也不进入业务路由。
			r.Response.WriteHeader(status)
			r.Exit()
			return
		}
		r.Middleware.Next()
	}, nil
}

func parseCORSOrigins(values []string) (map[string]bool, error) {
	origins := make(map[string]bool, len(values))
	for _, value := range values {
		origin := strings.TrimSpace(value)
		u, err := url.Parse(origin)
		if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
			u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
			strings.ContainsAny(origin, "*?#") || origin != u.Scheme+"://"+u.Host {
			return nil, fmt.Errorf("invalid server.cors.allowedOrigins entry %q: expected an exact HTTP(S) origin without path", value)
		}
		origins[origin] = true
	}
	return origins, nil
}

// applyCORS returns 0 to continue routing, or an HTTP status to end preflight.
func applyCORS(headers http.Header, request *http.Request, origins map[string]bool) int {
	headers.Add("Vary", "Origin")
	origin := request.Header.Get("Origin")
	if origin == "" {
		return 0
	}
	preflight := request.Method == http.MethodOptions && request.Header.Get("Access-Control-Request-Method") != ""
	if preflight {
		headers.Add("Vary", "Access-Control-Request-Method")
		headers.Add("Vary", "Access-Control-Request-Headers")
	}
	if !origins[origin] {
		if preflight {
			return http.StatusForbidden
		}
		return 0
	}
	headers.Set("Access-Control-Allow-Origin", origin)
	headers.Set("Access-Control-Expose-Headers", "Content-Disposition")
	if !preflight {
		return 0
	}
	method := request.Header.Get("Access-Control-Request-Method")
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
	default:
		return http.StatusForbidden
	}
	for _, value := range request.Header.Values("Access-Control-Request-Headers") {
		for _, name := range strings.Split(value, ",") {
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "content-type", "x-token", "x-request-id", "authorization", "accept":
			default:
				return http.StatusForbidden
			}
		}
	}
	headers.Set("Access-Control-Allow-Methods", corsMethods)
	headers.Set("Access-Control-Allow-Headers", corsHeaders)
	headers.Set("Access-Control-Max-Age", "600")
	return http.StatusNoContent
}
