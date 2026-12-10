package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/auth"
)

// Ensure an external business package can use the public API without internal imports.
var (
	_ func(context.Context, string) (*auth.LoginAccount, error) = auth.FindLoginAccount
	_ func(context.Context, int) (*auth.LoginAccount, error) = auth.FindLoginAccountByID
	_ func(*ghttp.Request, string) error = auth.CheckLoginRate
	_ func(*ghttp.Request) error = auth.CheckLoginIP
	_ func(*ghttp.Request, *auth.LoginAccount) (*auth.LoginResult, error) = auth.CompleteLogin
	_ func(*ghttp.Request, string, *auth.LoginAccount, time.Time, error) = auth.RecordLoginAttempt
)

func TestCustomLoginHandlerCanBeRegistered(t *testing.T) {
	previous := auth.LoginHandler()
	t.Cleanup(func() { auth.SetLoginHandler(previous) })
	auth.SetLoginHandler(func(r *ghttp.Request) {
		// Business code may use arbitrary input and authentication factors.
	})
	if auth.LoginHandler() == nil {
		t.Fatal("custom login handler not registered")
	}
	if _, err := auth.CompleteLogin(nil, &auth.LoginAccount{}); err == nil {
		t.Fatal("empty account cannot receive a session")
	}
}
