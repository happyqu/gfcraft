package pageconfig

import "context"

// AdminFormPage 描述不依赖默认 CRUD 的独立表单页面。
type AdminFormPage interface {
	Key() string
	Title() string
	Permission() string
	Form() *Form
}

// FormLoadPage 用于为独立表单页面提供初始化数据。
type FormLoadPage interface {
	LoadForm(ctx context.Context) (FormData, error)
}

// FormSubmitPage 用于处理独立表单页面提交。
type FormSubmitPage interface {
	SubmitForm(ctx context.Context, data FormData) (*FormResult, error)
}
