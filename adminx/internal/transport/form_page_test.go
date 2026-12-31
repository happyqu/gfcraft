package transport

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
)

type testAdminFormPage struct {
	pageconfig.BasePage
	value     pageconfig.FormData
	submitted pageconfig.FormData
}

func newTestAdminFormPage() *testAdminFormPage {
	return &testAdminFormPage{
		BasePage: pageconfig.NewBasePage("test:config").WithTitle("测试配置"),
		value: pageconfig.FormData{
			"name":           "已保存名称",
			"enabled":        1,
			"display_content": "示例内容",
			"secret":         "不应返回",
		},
	}
}

func (p *testAdminFormPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Default("默认名称").Required()
	form.Display("display_content", "纯显示").With(func(value any) string {
		return "<strong>" + fmt.Sprint(value) + "</strong>"
	})
	form.Switch("enabled", "启用").Default(0)
	return form
}

func (p *testAdminFormPage) LoadForm(ctx context.Context) (pageconfig.FormData, error) {
	return p.value, nil
}

func (p *testAdminFormPage) SubmitForm(ctx context.Context, data pageconfig.FormData) (*pageconfig.FormResult, error) {
	p.submitted = data
	return &pageconfig.FormResult{Message: "保存成功"}, nil
}

func TestBuildFormPageSchema(t *testing.T) {
	formSchema := schema.BuildFormPageSchema(newTestAdminFormPage())
	if formSchema.PageType != "form" {
		t.Fatalf("PageType = %q, want form", formSchema.PageType)
	}
	if formSchema.Key != "test:config" {
		t.Fatalf("Key = %q, want test:config", formSchema.Key)
	}
	if len(formSchema.Form.Fields) != 3 {
		t.Fatalf("form fields length = %d, want 3", len(formSchema.Form.Fields))
	}
}

func TestGetFormValue(t *testing.T) {
	res, err := getFormValue(context.Background(), newTestAdminFormPage())
	if err != nil {
		t.Fatalf("getFormValue() error = %v", err)
	}
	if res.Value.String("name") != "已保存名称" {
		t.Fatalf("name = %q, want 已保存名称", res.Value.String("name"))
	}
	if res.Value.String("display_content") != "<strong>示例内容</strong>" {
		t.Fatalf("display_content = %q, want rendered html", res.Value.String("display_content"))
	}
	if _, exists := res.Value["secret"]; exists {
		t.Fatalf("undeclared form value returned: %#v", res.Value)
	}
}

func TestSubmitForm(t *testing.T) {
	page := newTestAdminFormPage()
	req := formSubmitReq{"name": "新名称", "enabled": 1}
	res, err := submitForm(context.Background(), page, &req)
	if err != nil {
		t.Fatalf("submitForm() error = %v", err)
	}
	if res.FormResult == nil || res.Message != "保存成功" {
		t.Fatalf("result = %#v, want 保存成功", res.FormResult)
	}
	if page.submitted.String("name") != "新名称" {
		t.Fatalf("submitted name = %q, want 新名称", page.submitted.String("name"))
	}
}

type testUploadPage struct{ *testAdminFormPage }

func (*testUploadPage) Grid() *pageconfig.Grid     { return nil }
func (*testUploadPage) Filter() *pageconfig.Filter { return nil }
func (*testUploadPage) Detail() *pageconfig.Detail { return nil }

func TestAttachmentRoutesExposeUpload(t *testing.T) {
	s := ghttp.GetServer(t.Name())
	s.SetAddr("127.0.0.1:0")
	page := newTestAdminFormPage()
	s.Group("/records", func(group *ghttp.RouterGroup) { Mount(group, &testUploadPage{page}) })
	s.Group("/form", func(group *ghttp.RouterGroup) { MountForm(group, page) })
	action := pageconfig.NewAction("attach", "附件").Access(pageconfig.Permission("admin:files:attach"))
	s.Group("/actions", func(group *ghttp.RouterGroup) { MountGlobalActions(group, action) })
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Shutdown(); err != nil {
			t.Error(err)
		}
	})
	wantUploads := map[string]bool{"/records/upload": true, "/form/upload": true, "/actions/action/attach/upload": true}
	for _, route := range s.GetRoutes() {
		if strings.HasSuffix(route.Route, "/upload/delete") {
			t.Errorf("unexpected file deletion route %s", route.Route)
		}
		if route.Method == http.MethodPost {
			delete(wantUploads, route.Route)
		}
	}
	if len(wantUploads) != 0 {
		t.Fatalf("missing upload routes: %v", wantUploads)
	}
}
