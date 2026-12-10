package engine

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/engine/record"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/utils/exception"
)

// GetFormValue 读取独立表单页面的初始化数据。
func GetFormValue(ctx context.Context, page pageconfig.AdminFormPage) (pageconfig.FormData, error) {
	loadPage, ok := page.(pageconfig.FormLoadPage)
	if !ok {
		return pageconfig.FormData{}, nil
	}
	value, err := loadPage.LoadForm(ctx)
	if err != nil {
		return nil, err
	}
	if value == nil {
		value = pageconfig.FormData{}
	}
	configured := page.Form()
	record.ApplyDisplayFormValues(configured, map[string]any(value))
	if configured != nil {
		value = pageconfig.FormData(access.ProjectFields(
			map[string]any(value),
			access.FormResponseFields(access.WithFieldAuthorization(ctx), configured),
		))
	}
	fields := make([]pageconfig.Field, 0)
	formFields := pageconfig.FormDataFields(configured)
	for _, field := range formFields {
		fields = append(fields, field.Field)
	}
	if err := record.ResolveFormStorageFields(ctx, formFields, fields, value); err != nil {
		return nil, err
	}
	return value, nil
}

// SubmitForm 校验并提交独立表单页面。
func SubmitForm(ctx context.Context, page pageconfig.AdminFormPage, input map[string]any) (*pageconfig.FormResult, error) {
	ctx = upload.WithUploadResource(ctx, page.Key())
	submitPage, ok := page.(pageconfig.FormSubmitPage)
	if !ok {
		return nil, exception.Error("页面未配置提交处理")
	}
	ctx = access.WithFieldAuthorization(ctx)
	configured := page.Form()
	if err := access.CheckFormFieldInput(ctx, configured, input); err != nil {
		return nil, err
	}
	data, err := form.PrepareStandaloneData(ctx, configured, input)
	if err != nil {
		return nil, err
	}
	result, err := submitPage.SubmitForm(ctx, data)
	if err != nil {
		return nil, err
	}
	return form.ValidateFormResult(result)
}

// GetFormOptions 查询独立表单页面的动态选项。
func GetFormOptions(ctx context.Context, page pageconfig.AdminFormPage, fieldName string, params map[string]any) (pageconfig.Options, error) {
	return query.FormOptions(ctx, page, page.Form(), fieldName, params)
}
