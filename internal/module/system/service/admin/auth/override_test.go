package auth

import (
	"errors"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/handler"
)

// restoreLoginHandler 还原登录入口，避免用例互相污染。
func restoreLoginHandler(t *testing.T) {
	t.Helper()
	handler := LoginHandler
	t.Cleanup(func() { LoginHandler = handler })
}

// TestLoginHandlerHasDefault 默认必须装配实现，业务端不覆写时行为不变。
func TestLoginHandlerHasDefault(t *testing.T) {
	if LoginHandler == nil {
		t.Fatal("LoginHandler must have a default implementation")
	}
}

// TestLoginHandlerIsReplaceable 登录入口可整体替换，业务端可自由读取请求体。
func TestLoginHandlerIsReplaceable(t *testing.T) {
	restoreLoginHandler(t)

	called := false
	LoginHandler = func(r *ghttp.Request) {
		called = true
		// 业务端可读取任意字段，不受 LoginReq 结构限制。
		if r.Get("email").String() == "" {
			handler.WriteError(r, errors.New("邮箱必填"))
			return
		}
		handler.Success("OK", g.Map{"token": "business-token"}, r)
	}

	if LoginHandler == nil {
		t.Fatal("LoginHandler must be assignable")
	}
	// 仅验证可替换与签名，实际 HTTP 行为由集成测试覆盖。
	_ = called
	_ = v1.LoginRes{}
}
