package schema

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// FormPageSchema 是独立表单页面的前端元数据。
type FormPageSchema struct {
	Key        string     `json:"key"`
	Title      string     `json:"title"`
	Permission string     `json:"permission"`
	PageType   string     `json:"pageType"`
	Form       FormSchema `json:"form"`
}

// BuildFormPageSchema 将独立表单页配置转换为前端 schema。
func BuildFormPageSchema(page pageconfig.AdminFormPage) FormPageSchema {
	return FormPageSchema{
		Key:        page.Key(),
		Title:      page.Title(),
		Permission: adminPermission(page.Permission()),
		PageType:   "form",
		Form:       buildFormSchema(page.Form()),
	}
}

// BuildFormPageRequestSchema 构建带字段权限裁剪的独立表单页 schema。
func BuildFormPageRequestSchema(ctx context.Context, page pageconfig.AdminFormPage) FormPageSchema {
	result := BuildFormPageSchema(page)
	result.Form = AuthorizeFormSchema(access.WithFieldAuthorization(ctx), page.Form(), result.Form)
	return result
}
