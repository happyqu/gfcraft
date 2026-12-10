package handler

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Wrap 包装一个 handler 函数，提供请求解析和响应写入。
// handler 函数应接收 context 和请求指针，返回响应指针和错误。
func Wrap[Req any, Res any](handler func(context.Context, *Req) (*Res, error)) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		var req Req
		if err := r.Parse(&req); err != nil {
			WriteError(r, err)
			return
		}

		res, err := handler(r.Context(), &req)
		if err != nil {
			WriteError(r, err)
			return
		}

		Success("OK", res, r)
	}
}

// WrapEmpty 包装一个不需要请求体的 handler 函数。
// handler 函数应接收 context，返回响应指针和错误。
func WrapEmpty[Res any](handler func(context.Context) (*Res, error)) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		res, err := handler(r.Context())
		if err != nil {
			WriteError(r, err)
			return
		}

		Success("OK", res, r)
	}
}
