package handler

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// WriteError records the request error and delegates response formatting to the shared policy.
func WriteError(r *ghttp.Request, err error) {
	r.SetError(err)
	FailByError(err, "系统错误", r)
}
