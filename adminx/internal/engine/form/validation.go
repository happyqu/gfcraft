package form

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// AllowedFormData 按表单声明生成可写入主表的字段集合。
func AllowedFormData(ctx context.Context, page pageconfig.Page, data map[string]any) (gdb.Map, error) {
	result := gdb.Map{}
	configured := page.Form()
	if configured == nil {
		return result, nil
	}
	ignored := pageconfig.IgnoredFormFields(configured)
	for _, field := range pageconfig.FormDataFields(configured) {
		if pageconfig.IsDisplayOnlyField(field.Field) || field.Disabled || field.Readonly {
			continue
		}
		if pageconfig.FieldColumn(field.Field) == "id" {
			continue
		}
		if ignored[pageconfig.ClientFieldName(field.Name)] || ignored[field.Name] || ignored[pageconfig.FieldColumn(field.Field)] {
			continue
		}
		if field.OptimisticLockValue || pageconfig.IsRelationalField(field.Field) {
			continue
		}
		if value, ok := SubmittedFieldValue(ctx, field, data); ok {
			var err error
			value, err = CleanNestedValue(ctx, field, value)
			if err != nil {
				return nil, err
			}
			if IsUploadFormField(field.Type) {
				value, err = NormalizeUploadFormValue(ctx, field.Type, value)
				if err != nil {
					return nil, err
				}
			}
			result[pageconfig.FieldColumn(field.Field)] = value
		}
	}
	return result, nil
}

// NormalizeSubmittedData 将已提交值同步到客户端名、字段名和数据库列名。
func NormalizeSubmittedData(ctx context.Context, page pageconfig.Page, data pageconfig.FormData) {
	configured := page.Form()
	if configured == nil {
		return
	}
	for _, field := range pageconfig.FormDataFields(configured) {
		value, ok := SubmittedFieldValue(ctx, field, map[string]any(data))
		if !ok {
			continue
		}
		data.Set(pageconfig.ClientFieldName(field.Name), value)
		data.Set(field.Name, value)
		data.Set(pageconfig.FieldColumn(field.Field), value)
	}
}

// ValidateFormData 校验表单字段、嵌套数据和自定义校验器。
func ValidateFormData(ctx context.Context, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	return validateFormData(ctx, nil, page, configured, data, id, nestedWrites...)
}

// ValidateFormDataTx 在指定事务内校验表单字段、嵌套数据和自定义校验器。
func ValidateFormDataTx(ctx context.Context, tx gdb.TX, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	return validateFormData(ctx, tx, page, configured, data, id, nestedWrites...)
}

func validateFormData(ctx context.Context, tx gdb.TX, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	if configured == nil {
		return nil
	}
	if err := validateFormFields(ctx, tx, page, configured, data, id, nestedWrites...); err != nil {
		return err
	}
	return runFormValidators(ctx, configured, pageconfig.FormData(data))
}

// ValidateFormFields 只校验字段声明，不执行上传或数据清洗。
func ValidateFormFields(ctx context.Context, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	return validateFormFields(ctx, nil, page, configured, data, id, nestedWrites...)
}

// ValidateFormFieldsTx 在指定事务内只校验字段声明，不执行上传或数据清洗。
func ValidateFormFieldsTx(ctx context.Context, tx gdb.TX, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	return validateFormFields(ctx, tx, page, configured, data, id, nestedWrites...)
}

func validateFormFields(ctx context.Context, tx gdb.TX, page pageconfig.Page, configured *pageconfig.Form, data map[string]any, id int, nestedWrites ...map[string]any) error {
	ignored := pageconfig.IgnoredFormFields(configured)
	for _, field := range pageconfig.FormDataFields(configured) {
		if pageconfig.IsDisplayOnlyField(field.Field) || field.Disabled || field.Readonly {
			continue
		}
		if ignored[pageconfig.ClientFieldName(field.Name)] || ignored[field.Name] || ignored[pageconfig.FieldColumn(field.Field)] {
			continue
		}
		value, ok := SubmittedFieldValue(ctx, field, data)
		if !ok && !access.CanWrite(ctx, field.Field) {
			continue
		}
		if field.Required && (!ok || pageconfig.IsEmptyValue(value)) {
			return exception.Error(fmt.Sprintf("%s不能为空", field.Label))
		}
		validateNested := ok
		if len(nestedWrites) > 0 {
			_, validateNested = InputFieldValue(field, nestedWrites[0])
		}
		if validateNested {
			if err := validateNestedFormValue(ctx, tx, field, value); err != nil {
				return err
			}
		}
		if !ok || pageconfig.IsEmptyValue(value) {
			continue
		}
		if err := validateFieldRules(field, value); err != nil {
			return err
		}
		if field.UniqueValueValue && page != nil && validateNested {
			if err := validateUniqueFieldValue(ctx, tx, page, field, value, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateItemCount(field *pageconfig.FormField, count int) error {
	if min := gconv.Int(field.Props["min"]); min > 0 && count < min {
		return exception.Errorf("%s至少需要 %d 条记录", field.Label, min)
	}
	if max := gconv.Int(field.Props["max"]); max > 0 && count > max {
		return exception.Errorf("%s最多允许 %d 条记录", field.Label, max)
	}
	return nil
}

func validateNestedFormValue(ctx context.Context, tx gdb.TX, field *pageconfig.FormField, value any) error {
	switch field.Type {
	case pageconfig.FormFieldList:
		if field.Props["min"] == nil && field.Props["max"] == nil {
			return nil
		}
		if value == nil {
			return validateItemCount(field, 0)
		}
		items := reflect.ValueOf(value)
		if items.Kind() != reflect.Slice && items.Kind() != reflect.Array {
			return exception.Errorf("%s必须是数组", field.Label)
		}
		return validateItemCount(field, items.Len())
	case pageconfig.FormFieldEmbeds, pageconfig.FormFieldHasOne:
		if value == nil {
			return nil
		}
		object, ok := value.(map[string]any)
		if !ok {
			return exception.Errorf("%s必须是对象", field.Label)
		}
		if field.Type == pageconfig.FormFieldHasOne && len(object) == 0 {
			return nil
		}
		return validateFormFields(ctx, tx, nil, &pageconfig.Form{Fields: SchemaFormFields(field.Props)}, object, 0)
	case pageconfig.FormFieldTable, pageconfig.FormFieldHasMany:
		if value == nil {
			value = []any{}
		}
		items, err := NestedObjectList(field, value)
		if err != nil {
			return err
		}
		if err := validateItemCount(field, len(items)); err != nil {
			return err
		}
		for _, item := range items {
			if err := validateFormFields(ctx, tx, nil, &pageconfig.Form{Fields: SchemaFormFields(field.Props)}, item, 0); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateFieldRules(field *pageconfig.FormField, value any) error {
	text := gconv.String(value)
	for _, rule := range field.Rules {
		if rule.Name == "min" && field.Type == pageconfig.FormFieldNumber {
			minimum, err := strconv.ParseFloat(gconv.String(rule.Value), 64)
			if err != nil || math.IsNaN(minimum) || math.IsInf(minimum, 0) {
				return exception.Errorf("%s校验规则无效", field.Label)
			}
			number, err := strconv.ParseFloat(text, 64)
			if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
				return exception.Errorf("%s必须是有效数值", field.Label)
			}
			if number < minimum {
				if rule.Message != "" {
					return exception.Error(rule.Message)
				}
				return exception.Errorf("%s不能小于%s", field.Label, gconv.String(rule.Value))
			}
			continue
		}
		if rule.Name != "regex" {
			continue
		}
		pattern := gconv.String(rule.Value)
		if pattern == "" {
			continue
		}
		matched, err := regexp.MatchString(pattern, text)
		if err != nil {
			return exception.Error(fmt.Sprintf("%s校验规则无效", field.Label))
		}
		if !matched {
			if rule.Message != "" {
				return exception.Error(rule.Message)
			}
			return exception.Error(fmt.Sprintf("%s格式不正确", field.Label))
		}
	}
	return nil
}

func validateUniqueFieldValue(ctx context.Context, tx gdb.TX, page pageconfig.Page, field *pageconfig.FormField, value any, id int) error {
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return err
	}
	if tx != nil {
		model = model.TX(tx)
	}
	query := model.Where(pageconfig.FieldColumn(field.Field), value)
	if id > 0 {
		query = query.Where("id <> ?", id)
	}
	count, err := query.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		message := field.UniqueValueMessage
		if message == "" {
			message = fmt.Sprintf("%s已存在", field.Label)
		}
		return exception.Error(message)
	}
	return nil
}

func runFormValidators(ctx context.Context, configured *pageconfig.Form, data pageconfig.FormData) error {
	for _, validator := range configured.Validators {
		if validator == nil {
			continue
		}
		if err := validator(ctx, data); err != nil {
			return err
		}
	}
	return nil
}

// SubmittedFieldValue 按表单字段读取请求体或上传文件中的提交值。
func SubmittedFieldValue(ctx context.Context, field *pageconfig.FormField, data map[string]any) (any, bool) {
	for _, name := range []string{pageconfig.ClientFieldName(field.Name), field.Name, pageconfig.FieldColumn(field.Field)} {
		if value, ok := FormFieldValue(ctx, name, data); ok {
			return value, true
		}
	}
	return nil, false
}
