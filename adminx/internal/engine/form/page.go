package form

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// PrepareStandaloneData 为独立表单和 Action 表单准备已校验的提交数据。
func PrepareStandaloneData(ctx context.Context, configured *pageconfig.Form, input map[string]any) (pageconfig.FormData, error) {
	if err := CheckInput(ctx, configured, input); err != nil {
		return nil, err
	}
	data := ClientFormData(configured, input)
	if err := normalizeStandaloneUploads(ctx, configured, data); err != nil {
		return nil, err
	}
	if err := ValidateFormData(ctx, nil, configured, data, 0); err != nil {
		return nil, err
	}
	return data, nil
}

func normalizeStandaloneUploads(ctx context.Context, configured *pageconfig.Form, data pageconfig.FormData) error {
	if configured == nil {
		return nil
	}
	for _, field := range configured.Fields {
		value, ok := FormFieldValue(ctx, field.Name, map[string]any(data))
		if !ok || !IsUploadFormField(field.Type) {
			continue
		}
		normalized, err := NormalizeUploadFormValue(ctx, field.Type, value)
		if err != nil {
			return err
		}
		data.Set(field.Name, normalized)
	}
	return nil
}

// ValidateFormResult 将页面处理器返回的显式错误提升为 Go error。
func ValidateFormResult(result *pageconfig.FormResult) (*pageconfig.FormResult, error) {
	if result != nil && result.Error != "" {
		return nil, exception.Error(result.Error)
	}
	return result, nil
}
