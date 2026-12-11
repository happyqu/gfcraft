package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
)

func TestAdminModuleRequiresLogin(t *testing.T) {
	server := ghttp.GetServer(t.Name())
	server.SetAddr("127.0.0.1:0")
	server.SetFileServerEnabled(false)
	business := ModuleRoute{
		Key: "example",
		Register: func(group *ghttp.RouterGroup) {
			group.GET("/plain", func(r *ghttp.Request) {
				handler.Success("OK", nil, r)
			})
			group.Group("/nested", func(group *ghttp.RouterGroup) {
				group.GET("/plain", func(r *ghttp.Request) {
					handler.Success("OK", nil, r)
				})
			})
		},
	}
	server.Group("/", func(root *ghttp.RouterGroup) {
		root.Group("/admin", func(admin *ghttp.RouterGroup) {
			// A sibling public route must not inherit the business module's guard.
			admin.GET("/public-test", func(r *ghttp.Request) {
				handler.Success("OK", nil, r)
			})
			mountAdminModule(admin, business)
		})
		registerAdmin(root, Options{})
		registerAPI(root, []ModuleRoute{business})
	})

	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Shutdown(); err != nil {
			t.Error(err)
		}
	})

	client := &http.Client{Timeout: 5 * time.Second}
	for _, tc := range []struct {
		path string
		code int
	}{
		{path: "/admin/example/plain", code: 401},
		{path: "/admin/example/nested/plain", code: 401},
		{path: "/admin/runtime-log/list", code: 401},
		{path: "/admin/runtime-log/read?name=app.log", code: 401},
		{path: "/api/example/plain", code: 0},
		{path: "/api/example/nested/plain", code: 0},
		{path: "/admin/public-test", code: 0},
	} {
		t.Run(tc.path, func(t *testing.T) {
			resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", server.GetListenedPort(), tc.path))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var result struct {
				Success bool `json:"success"`
				Code    int  `json:"code"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
			if result.Code != tc.code || result.Success != (tc.code == 0) {
				t.Fatalf("unexpected response: %+v, want code %d", result, tc.code)
			}
		})
	}
}
