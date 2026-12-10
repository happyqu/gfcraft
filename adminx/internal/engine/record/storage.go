package record

import (
	"context"
	"encoding/json"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"

	"github.com/gogf/gf/v2/util/gconv"
)

// ResolveStorageFields 只在 AdminX 声明的文件字段上生成 ref+url 文件视图。
func ResolveStorageFields(ctx context.Context, page pageconfig.Page, row map[string]any) error {
	return ResolveFormStorageFields(ctx, pageconfig.FormDataFields(page.Form()), PageFields(page), row)
}

func ResolveFormStorageFields(ctx context.Context, formFields []*pageconfig.FormField, fields []pageconfig.Field, row map[string]any) error {
	for _, field := range fields {
		if isStorageField(field.Type) {
			name := pageconfig.ClientFieldName(field.Name)
			value, err := storageView(ctx, row[name])
			if err != nil {
				return err
			}
			row[name] = value
		}
	}
	for _, field := range formFields {
		if !isNestedField(field.Type) {
			continue
		}
		name := pageconfig.ClientFieldName(field.Name)
		value, err := resolveNestedStorage(ctx, field, row[name])
		if err != nil {
			return err
		}
		row[name] = value
	}
	return nil
}

func resolveNestedStorage(ctx context.Context, field *pageconfig.FormField, value any) (any, error) {
	switch typed := value.(type) {
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			resolved, err := resolveNestedStorage(ctx, field, item)
			if err != nil {
				return nil, err
			}
			result = append(result, resolved)
		}
		return result, nil
	case []map[string]any:
		result := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			resolved, err := resolveNestedObject(ctx, field, item)
			if err != nil {
				return nil, err
			}
			result = append(result, resolved)
		}
		return result, nil
	case map[string]any:
		return resolveNestedObject(ctx, field, typed)
	case string:
		var decoded any
		if err := json.Unmarshal([]byte(typed), &decoded); err != nil {
			return value, nil
		}
		if decoded == nil || decoded == typed {
			return value, nil
		}
		return resolveNestedStorage(ctx, field, decoded)
	default:
		return value, nil
	}
}

func resolveNestedObject(ctx context.Context, field *pageconfig.FormField, value map[string]any) (map[string]any, error) {
	items, _ := field.Props["fields"].([]map[string]any)
	if columns, ok := field.Props["columns"].([]map[string]any); ok {
		items = columns
	}
	for _, child := range items {
		name := pageconfig.ClientFieldName(gconv.String(child["name"]))
		childType := gconv.String(child["type"])
		if isStorageField(childType) {
			resolved, err := storageView(ctx, value[name])
			if err != nil {
				return nil, err
			}
			value[name] = resolved
		}
	}
	return value, nil
}

func storageView(ctx context.Context, value any) (any, error) {
	switch typed := value.(type) {
	case string:
		return upload.UploadView(ctx, typed)
	case []string:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			view, err := upload.UploadView(ctx, item)
			if err != nil {
				return nil, err
			}
			result = append(result, view)
		}
		return result, nil
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			view, err := storageView(ctx, item)
			if err != nil {
				return nil, err
			}
			result = append(result, view)
		}
		return result, nil
	default:
		if value == nil {
			return nil, nil
		}
		return upload.UploadView(ctx, gconv.String(value))
	}
}

func isStorageField(value string) bool {
	return value == pageconfig.FormFieldImage || value == pageconfig.FormFieldImages ||
		value == pageconfig.FormFieldFile || value == pageconfig.FormFieldFiles
}

func isNestedField(value string) bool {
	return value == pageconfig.FormFieldTable || value == pageconfig.FormFieldEmbeds ||
		value == pageconfig.FormFieldHasOne || value == pageconfig.FormFieldHasMany
}
