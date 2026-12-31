package middleware

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/internal/module/system/service/admin/credential"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
)

func TestAdminSubjectReusesAuthenticatedRequestContext(t *testing.T) {
	const userID = 17
	want := coreCasbin.AdminSubject(userID)
	ctx := credential.WithIdentity(context.Background(), credential.Identity{
		UserID: userID, Username: "admin", PasswordVersion: "version",
	})
	request := &ghttp.Request{Request: httptest.NewRequest("GET", "/admin/example", nil).WithContext(ctx)}

	// No session or database is needed once this request has been authenticated.
	subject, ok := adminSubject(request)
	if !ok || subject != want || AuthenticatedAdminUserID(request.Context()) != userID {
		t.Fatalf("unexpected authenticated identity: %q, %v", subject, ok)
	}

	next := &ghttp.Request{Request: httptest.NewRequest("GET", "/admin/example", nil)}
	if AuthenticatedAdminSubject(next.Context()) != "" || AuthenticatedAdminUserID(next.Context()) != 0 {
		t.Fatal("authentication leaked to a new request")
	}
}
