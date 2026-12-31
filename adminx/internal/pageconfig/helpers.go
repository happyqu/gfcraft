package pageconfig

import "strings"

// NewField 创建未被具体页面容器包裹的字段声明。
func NewField(name string, label ...string) Field {
	return newField(name, label...)
}

// NewDividerField 创建表单或详情中的分割字段。
func NewDividerField(index int, title ...string) Field {
	return newDividerField(index, title...)
}

// ClientFieldName 将数据库字段名转换为前端使用的 camelCase 名称。
func ClientFieldName(column string) string {
	return clientFieldName(column)
}

// FieldColumn 返回字段实际对应的数据库列名。
func FieldColumn(field Field) string {
	if field.Column != "" {
		return field.Column
	}
	return field.Name
}

// IsDisplayOnlyField 判断字段是否只用于展示。
func IsDisplayOnlyField(field Field) bool {
	return field.Type == FormFieldDivider || field.Type == FormFieldDisplay
}

// IsRelationalField 判断字段是否为带子表配置的一对一或一对多关系。
func IsRelationalField(field Field) bool {
	if field.Type != FormFieldHasOne && field.Type != FormFieldHasMany {
		return false
	}
	_, hasTable := field.Props["table"].(string)
	_, hasFk := field.Props["foreignKey"].(string)
	return hasTable && hasFk
}

// GridColumnField 返回列表列对应的字段声明。
func GridColumnField(column *GridColumn) Field {
	field := column.Field
	if column.FromColumn != "" {
		field.Column = column.FromColumn
	}
	return field
}

// EditableGridColumn 返回列表页允许行内编辑的列。
func EditableGridColumn(page Page, fieldName string) *GridColumn {
	grid := page.Grid()
	if grid == nil || fieldName == "" {
		return nil
	}
	for _, column := range grid.Columns {
		if column.EditableValue && FieldMatches(GridColumnField(column), fieldName) {
			return column
		}
	}
	return nil
}

// InlineFormField 返回行内编辑列对应的可编辑表单字段。
func InlineFormField(form *Form, column *GridColumn) *FormField {
	if form == nil || column == nil {
		return nil
	}
	ignored := IgnoredFormFields(form)
	for _, field := range form.Fields {
		if FieldColumn(field.Field) != FieldColumn(GridColumnField(column)) {
			continue
		}
		if field.Disabled || field.Readonly || field.OptimisticLockValue || IsDisplayOnlyField(field.Field) ||
			IsRelationalField(field.Field) || FieldColumn(field.Field) == "id" ||
			ignored[field.Name] || ignored[ClientFieldName(field.Name)] || ignored[FieldColumn(field.Field)] {
			return nil
		}
		return field
	}
	return nil
}

// EffectiveDetail 返回页面声明的详情，未配置时根据列表和表单生成。
func EffectiveDetail(page Page, grid *Grid, form *Form) *Detail {
	if detail := page.Detail(); detail != nil {
		return detail
	}
	return NewDetailFromGridAndForm(grid, form)
}

// PageActions 返回页面声明的操作集合。
func PageActions(page Page) *Actions {
	actionPage, ok := page.(ActionPage)
	if !ok {
		return nil
	}
	return actionPage.Actions()
}

// RowActionConditionFields 返回行操作显示条件在客户端求值时依赖的字段。
func RowActionConditionFields(page Page) []Field {
	var actions []*Action
	if grid := page.Grid(); grid != nil {
		actions = append(actions, grid.RowActions...)
	}
	if configured := PageActions(page); configured != nil {
		for _, action := range configured.RowActions {
			if action != nil && (action.ScopeValue == "" || action.ScopeValue == ActionScopeRow) {
				actions = append(actions, action)
			}
		}
	}
	fields := make([]Field, 0)
	seen := map[string]bool{}
	for _, action := range actions {
		if action == nil {
			continue
		}
		for _, condition := range action.VisibleWhenValue {
			name := strings.TrimSpace(condition.Field)
			if name == "" {
				continue
			}
			key := clientFieldName(name)
			if seen[key] {
				continue
			}
			seen[key] = true
			fields = append(fields, NewField(name))
		}
	}
	return fields
}

// FieldMatches 判断字段是否与前端字段名、数据库字段名或别名匹配。
func FieldMatches(field Field, name string) bool {
	if name == "" {
		return false
	}
	name = clientFieldName(name)
	return clientFieldName(field.Name) == name || clientFieldName(field.Column) == name || clientFieldName(field.Alias) == name
}

// FormDataFields 展开复合表单控件对应的实际数据字段。
func FormDataFields(form *Form) []*FormField {
	return formDataFields(form)
}

// MappedFormTargets 返回复合表单控件映射出的数据字段名。
func MappedFormTargets(field *FormField) []string {
	return mappedFormTargets(field)
}

// IgnoredFormFields 返回表单及其映射字段中明确忽略的字段名。
func IgnoredFormFields(form *Form) map[string]bool {
	ignored := map[string]bool{}
	if form == nil {
		return ignored
	}
	for _, field := range form.IgnoredFields {
		ignored[field] = true
		ignored[clientFieldName(field)] = true
	}
	for _, field := range form.Fields {
		if !(ignored[field.Name] || ignored[clientFieldName(field.Name)] || ignored[FieldColumn(field.Field)]) {
			continue
		}
		for _, name := range mappedFormTargets(field) {
			ignored[name], ignored[clientFieldName(name)] = true, true
		}
	}
	return ignored
}

// IsEmptyValue 统一判断筛选和表单中空字符串、空集合等未提交值。
func IsEmptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []string:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	default:
		return false
	}
}
