// Package form 负责 AdminX 表单输入白名单、嵌套数据清洗、校验、Hook 和乐观锁。
//
// 本包不负责 CRUD 事务编排；主表事务仍由根 engine 统一控制。
package form

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/utils/exception"
)

// ClientFormData 复制客户端输入并移除不可编辑字段，供 Hook 前使用。
func ClientFormData(form *pageconfig.Form, input map[string]any) pageconfig.FormData {
	data := pageconfig.FormData{}
	for key, value := range input {
		data[key] = value
	}
	if form != nil {
		fields := append([]*pageconfig.FormField{}, form.Fields...)
		fields = append(fields, pageconfig.FormDataFields(form)...)
		for _, field := range fields {
			if ((field.Disabled || field.Readonly) && !field.OptimisticLockValue) || pageconfig.IsDisplayOnlyField(field.Field) {
				delete(data, field.Name)
				delete(data, pageconfig.ClientFieldName(field.Name))
				delete(data, pageconfig.FieldColumn(field.Field))
			}
		}
	}
	delete(data, "id")
	return data
}

// SchemaFormFields 将嵌套容器声明的 fields/columns 还原为表单字段。
func SchemaFormFields(props map[string]any) []*pageconfig.FormField {
	items := props["fields"]
	if columns, ok := props["columns"]; ok {
		items = columns
	}
	var maps []map[string]any
	switch items := items.(type) {
	case []map[string]any:
		maps = items
	case []any:
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				maps = append(maps, m)
			}
		}
	}
	fields := make([]*pageconfig.FormField, 0, len(maps))
	for _, item := range maps {
		if gconv.String(item["name"]) == "" {
			continue
		}
		field := &pageconfig.FormField{
			Field:    pageconfig.NewField(gconv.String(item["name"]), gconv.String(item["label"])),
			Required: gconv.Bool(item["required"]),
			Disabled: gconv.Bool(item["disabled"]),
			Readonly: gconv.Bool(item["readonly"]),
		}
		field.Type = gconv.String(item["type"])
		field.Column = gconv.String(item["column"])
		if itemProps, ok := item["props"].(map[string]any); ok {
			field.Props = itemProps
		}
		fields = append(fields, field)
	}
	return fields
}

// CleanNestedObject 按字段声明白名单清洗嵌套对象。
func CleanNestedObject(ctx context.Context, field *pageconfig.FormField, data map[string]any) (map[string]any, error) {
	fields := SchemaFormFields(field.Props)
	clean := map[string]any{}
	for _, child := range fields {
		column := pageconfig.FieldColumn(child.Field)
		if child.Disabled || child.Readonly || pageconfig.IsDisplayOnlyField(child.Field) {
			continue
		}
		if pageconfig.IsRelationalField(field.Field) && (column == "id" || column == "created_at" || column == "updated_at" || column == "deleted_at") {
			continue
		}
		value, ok := InputFieldValue(child, data)
		if child.Required && (!ok || pageconfig.IsEmptyValue(value)) {
			return nil, exception.Errorf("%s.%s不能为空", field.Label, child.Label)
		}
		if !ok {
			continue
		}
		value, err := CleanNestedValue(ctx, child, value)
		if err != nil {
			return nil, err
		}
		if IsUploadFormField(child.Type) {
			value, err = NormalizeUploadFormValue(ctx, child.Type, value)
			if err != nil {
				return nil, err
			}
		}
		clean[column] = value
	}
	return clean, nil
}

// CleanNestedValue 处理 JSON 对象、表格和关联集合的嵌套白名单。
func CleanNestedValue(ctx context.Context, field *pageconfig.FormField, value any) (any, error) {
	switch field.Type {
	case pageconfig.FormFieldHasOne, pageconfig.FormFieldEmbeds:
		if value == nil {
			return nil, nil
		}
		data, ok := value.(map[string]any)
		if !ok {
			return nil, exception.Errorf("%s必须是对象", field.Label)
		}
		if len(data) == 0 {
			return map[string]any{}, nil
		}
		return CleanNestedObject(ctx, field, data)
	case pageconfig.FormFieldHasMany, pageconfig.FormFieldTable:
		if value == nil {
			value = []any{}
		}
		items, err := NestedObjectList(field, value)
		if err != nil {
			return nil, err
		}
		if min := gconv.Int(field.Props["min"]); min > 0 && len(items) < min {
			return nil, exception.Errorf("%s至少需要 %d 条记录", field.Label, min)
		}
		if max := gconv.Int(field.Props["max"]); max > 0 && len(items) > max {
			return nil, exception.Errorf("%s最多允许 %d 条记录", field.Label, max)
		}
		clean := make([]any, 0, len(items))
		for _, item := range items {
			child, err := CleanNestedObject(ctx, field, item)
			if err != nil {
				return nil, err
			}
			clean = append(clean, child)
		}
		return clean, nil
	default:
		return value, nil
	}
}

// NestedObjectList 将提交的集合规范化为对象数组。
func NestedObjectList(field *pageconfig.FormField, raw any) ([]map[string]any, error) {
	switch items := raw.(type) {
	case []map[string]any:
		return items, nil
	case []any:
		result := make([]map[string]any, 0, len(items))
		for _, item := range items {
			data, ok := item.(map[string]any)
			if !ok {
				return nil, exception.Errorf("%s的每条记录必须是对象", field.Label)
			}
			result = append(result, data)
		}
		return result, nil
	default:
		return nil, exception.Errorf("%s必须是对象数组", field.Label)
	}
}

// InputFieldValue 按客户端名、字段名和数据库列名读取提交值。
func InputFieldValue(field *pageconfig.FormField, data map[string]any) (any, bool) {
	for _, key := range []string{pageconfig.ClientFieldName(field.Name), field.Name, pageconfig.FieldColumn(field.Field)} {
		if value, ok := data[key]; ok {
			return value, true
		}
	}
	return nil, false
}

// RelationInput 判断关联字段是否实际提交并返回其值。
func RelationInput(form *pageconfig.Form, field *pageconfig.FormField, data map[string]any) (any, bool) {
	ignored := pageconfig.IgnoredFormFields(form)
	if field.Disabled || field.Readonly || ignored[field.Name] ||
		ignored[pageconfig.ClientFieldName(field.Name)] || ignored[pageconfig.FieldColumn(field.Field)] {
		return nil, false
	}
	return InputFieldValue(field, data)
}

// FormFieldValue 同时读取请求体和 multipart 上传字段。
func FormFieldValue(ctx context.Context, name string, data map[string]any) (any, bool) {
	if value, ok := data[name]; ok {
		return value, true
	}
	request := ghttp.RequestFromCtx(ctx)
	if request == nil {
		return nil, false
	}
	file := request.GetUploadFile(name)
	if file == nil {
		return nil, false
	}
	return file, true
}

// IsUploadFormField 判断字段类型是否需要处理上传值。
func IsUploadFormField(fieldType string) bool {
	return fieldType == pageconfig.FormFieldImage || fieldType == pageconfig.FormFieldFile || fieldType == pageconfig.FormFieldFiles
}

// NormalizeUploadFormValue 保存上传文件或将 base64 图片落盘。
func NormalizeUploadFormValue(ctx context.Context, fieldType string, value any) (any, error) {
	kind := "file"
	if fieldType == pageconfig.FormFieldImage {
		kind = "image"
	}
	switch v := value.(type) {
	case *ghttp.UploadFile:
		return upload.SaveUploadFile(ctx, kind, v)
	case []string:
		values := make([]string, 0, len(v))
		for _, item := range v {
			resolved, err := NormalizeUploadFormValue(ctx, fieldType, item)
			if err != nil {
				return nil, err
			}
			if text, ok := resolved.(string); ok {
				values = append(values, text)
			}
		}
		return values, nil
	case []any:
		values := make([]any, 0, len(v))
		for _, item := range v {
			resolved, err := NormalizeUploadFormValue(ctx, fieldType, item)
			if err != nil {
				return nil, err
			}
			values = append(values, resolved)
		}
		return values, nil
	case string:
		if !isBase64UploadValue(v) {
			return upload.NormalizeUploadRef(ctx, v)
		}
		return upload.SaveUploadBase64(ctx, kind, "", v)
	case map[string]any:
		return upload.NormalizeUploadRef(ctx, v)
	default:
		return value, nil
	}
}

func isBase64UploadValue(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, "data:") && strings.Contains(value, ";base64,")
}
