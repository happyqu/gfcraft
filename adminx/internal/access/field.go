package access

import (
	"context"
	"slices"
	"strings"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// HasPermissions 判断字段是否声明了任何查看或修改限制。
func HasPermissions(field pageconfig.Field) bool {
	return field.ViewAccessRule != nil || field.WriteAccessRule != nil || len(field.InheritedViewRules) > 0
}

func viewRuleAllowed(ctx context.Context, rule pageconfig.FieldViewRule) bool {
	if FieldAccessAllowed(ctx, rule.View) {
		return true
	}
	if rule.Write == nil {
		return false
	}
	hasViewRule := strings.TrimSpace(rule.View.Permission) != "" ||
		slices.ContainsFunc(rule.View.Roles, func(role string) bool { return strings.TrimSpace(role) != "" })
	return hasViewRule && FieldAccessAllowed(ctx, *rule.Write)
}

// CanView 判断字段在当前请求中是否可见。
func CanView(ctx context.Context, field pageconfig.Field) bool {
	if field.ViewAccessRule != nil && !viewRuleAllowed(ctx, pageconfig.FieldViewRule{
		View:  *field.ViewAccessRule,
		Write: field.WriteAccessRule,
	}) {
		return false
	}
	for _, rule := range field.InheritedViewRules {
		if !viewRuleAllowed(ctx, rule) {
			return false
		}
	}
	return true
}

// CanWrite 判断字段在当前请求中是否可写。
func CanWrite(ctx context.Context, field pageconfig.Field) bool {
	return CanView(ctx, field) && (field.WriteAccessRule == nil || FieldAccessAllowed(ctx, *field.WriteAccessRule))
}

// FormPermissionFields 返回表单中声明了权限限制的字段。
func FormPermissionFields(form *pageconfig.Form) []pageconfig.Field {
	if form == nil {
		return nil
	}
	var fields []pageconfig.Field
	for _, field := range form.Fields {
		if !HasPermissions(field.Field) {
			continue
		}
		fields = append(fields, field.Field)
		for _, name := range pageconfig.MappedFormTargets(field) {
			target := field.Field
			target.Name, target.Column, target.Alias = name, "", ""
			fields = append(fields, target)
		}
	}
	return fields
}

// GridPermissionFields returns restricted grid fields including their source columns.
func GridPermissionFields(grid *pageconfig.Grid) []pageconfig.Field {
	var fields []pageconfig.Field
	if grid != nil {
		for _, column := range grid.Columns {
			if HasPermissions(column.Field) {
				fields = append(fields, pageconfig.GridColumnField(column))
			}
		}
	}
	return fields
}

// GridColumnAllowed checks all grid rules for the same source or response field.
// Form and explicitly configured detail policies remain independent.
func GridColumnAllowed(ctx context.Context, restricted []pageconfig.Field, column *pageconfig.GridColumn, write bool) bool {
	field := pageconfig.GridColumnField(column)
	if !CanView(ctx, field) || (write && !CanWrite(ctx, field)) {
		return false
	}
	for _, rule := range restricted {
		if !strings.EqualFold(pageconfig.FieldColumn(rule), pageconfig.FieldColumn(field)) &&
			rule.Name != field.Name {
			continue
		}
		if !CanView(ctx, rule) || (write && !CanWrite(ctx, rule)) {
			return false
		}
	}
	return true
}

// PagePermissionFields 返回页面所有声明了权限限制的字段。
func PagePermissionFields(page pageconfig.Page) []pageconfig.Field {
	fields := GridPermissionFields(page.Grid())
	if filter := page.Filter(); filter != nil {
		for _, field := range filter.Fields {
			if HasPermissions(field.Field) {
				fields = append(fields, field.Field)
			}
		}
	}
	if detail := page.Detail(); detail != nil {
		for _, field := range detail.Fields {
			if HasPermissions(field.Field) {
				fields = append(fields, field.Field)
			}
		}
	}
	return append(fields, FormPermissionFields(page.Form())...)
}

// QueryFieldVisible 判断查询字段是否允许客户端指定。
func QueryFieldVisible(ctx context.Context, fields []pageconfig.Field, name string) bool {
	for _, field := range fields {
		if (pageconfig.FieldMatches(field, name) || pageconfig.FieldColumn(field) == name || (field.Alias != "" && field.Alias == name)) && !CanView(ctx, field) {
			return false
		}
	}
	return true
}

// CheckFieldNames rejects invalid business keys without rewriting them.
// Protocol metadata and opaque JSON values are handled by their own callers.
func CheckFieldNames(input map[string]any) error {
	for name := range input {
		if !fields.ValidFieldName(name) {
			return exception.Errorf("字段名 %q 必须使用 snake_case", name)
		}
	}
	return nil
}

// CheckFormFieldInput 拒绝非法名称及客户端提交无权修改的字段。
func CheckFormFieldInput(ctx context.Context, form *pageconfig.Form, input map[string]any) error {
	if err := CheckFieldNames(input); err != nil {
		return err
	}
	restricted := FormPermissionFields(form)
	if len(restricted) == 0 {
		return nil
	}
	candidates := pageconfig.FormDataFields(form)
	for _, field := range restricted {
		if CanWrite(ctx, field) {
			continue
		}
		for _, candidate := range candidates {
			if pageconfig.FieldColumn(candidate.Field) == pageconfig.FieldColumn(field) {
				if _, exists := input[candidate.Name]; exists {
					return FieldForbidden()
				}
			}
		}
		// Explicit SQL mappings are not accepted as alternate input names,
		// but must still be rejected as protected sources before business hooks.
		for _, name := range []string{field.Name, pageconfig.FieldColumn(field), field.Alias} {
			if name == "" {
				continue
			}
			if _, exists := input[name]; exists {
				return FieldForbidden()
			}
		}
	}
	return nil
}

func inlineFormField(form *pageconfig.Form, column *pageconfig.GridColumn) *pageconfig.FormField {
	if form == nil {
		return nil
	}
	ignored := pageconfig.IgnoredFormFields(form)
	for _, field := range form.Fields {
		if pageconfig.FieldColumn(field.Field) != pageconfig.FieldColumn(pageconfig.GridColumnField(column)) {
			continue
		}
		if field.Disabled || field.Readonly || field.OptimisticLockValue || pageconfig.IsDisplayOnlyField(field.Field) ||
			pageconfig.IsRelationalField(field.Field) || pageconfig.FieldColumn(field.Field) == "id" ||
			ignored[field.Name] {
			return nil
		}
		return field
	}
	return nil
}

// CanEditGridField 判断列表字段是否允许当前用户行内编辑。
func CanEditGridField(ctx context.Context, form *pageconfig.Form, column *pageconfig.GridColumn) bool {
	if !column.EditableValue || !CanWrite(ctx, column.Field) {
		return false
	}
	field := inlineFormField(form, column)
	return field != nil && CanWrite(ctx, field.Field)
}

// FormResponseFields 返回表单中对当前用户可见的字段集合。
func FormResponseFields(ctx context.Context, form *pageconfig.Form) map[string]bool {
	fields := map[string]bool{"id": true}
	if form == nil {
		return fields
	}
	for _, field := range form.Fields {
		if !CanView(ctx, field.Field) {
			continue
		}
		fields[field.Name] = true
		for _, name := range pageconfig.MappedFormTargets(field) {
			fields[name] = true
		}
	}
	return fields
}

// ProjectFields 按允许字段集合裁剪响应数据。
func ProjectFields(row map[string]any, allowed map[string]bool) map[string]any {
	projected := make(map[string]any, len(allowed))
	for name, value := range row {
		if allowed[name] {
			projected[name] = value
		}
	}
	return projected
}

// VisibleQuickSearch 返回当前用户可见的快捷搜索字段。
func VisibleQuickSearch(ctx context.Context, page pageconfig.Page, grid *pageconfig.Grid) []string {
	permissions := PagePermissionFields(page)
	var fields []string
	for _, name := range grid.QuickSearch {
		if QueryFieldVisible(ctx, permissions, name) {
			fields = append(fields, name)
		}
	}
	return fields
}

// AuthorizedExportColumns 过滤当前用户无权导出的字段。
func AuthorizedExportColumns(ctx context.Context, page pageconfig.Page, columns []*pageconfig.ExportColumn) []*pageconfig.ExportColumn {
	fields := PagePermissionFields(page)
	allowed := columns[:0]
	for _, column := range columns {
		if QueryFieldVisible(ctx, fields, column.Name) && QueryFieldVisible(ctx, fields, pageconfig.FieldColumn(column.Field)) {
			allowed = append(allowed, column)
		}
	}
	return allowed
}

// CanRunCustomExport 确认自定义导出没有绕过字段查看权限。
func CanRunCustomExport(ctx context.Context, page pageconfig.Page) bool {
	for _, field := range PagePermissionFields(page) {
		if !CanView(ctx, field) {
			return false
		}
	}
	return true
}
