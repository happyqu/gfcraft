package transport

import (
	"context"
	"fmt"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
	"testing"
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
			"displayContent": "示例内容",
			"secret":         "不应返回",
		},
	}
}

func (p *testAdminFormPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Default("默认名称").Required()
	form.Display("displayContent", "纯显示").With(func(value any) string {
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
	if res.Value.String("displayContent") != "<strong>示例内容</strong>" {
		t.Fatalf("displayContent = %q, want rendered html", res.Value.String("displayContent"))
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
