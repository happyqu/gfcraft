package query

import (
	"context"
	"strings"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/util/gconv"
)

// DefaultSearchableOptionLimit 是可搜索选项未配置上限时的默认条数。
const DefaultSearchableOptionLimit = 20

// GetOptions 按请求用途和字段权限读取页面动态选项。
func GetOptions(ctx context.Context, page pageconfig.Page, fieldName string, params map[string]any) (*dto.OptionsOutput, error) {
	permissions := access.PagePermissionFields(page)
	if len(permissions) == 0 {
		field, ok := findOptionSourceField(page, fieldName)
		return PageOptionsByField(ctx, page, field, ok, params)
	}
	ctx = access.WithFieldAuthorization(ctx)
	scope := gconv.String(params["_adminxOptionScope"])
	form, filter := page.Form(), page.Filter()
	var field pageconfig.Field
	var ok bool
	switch scope {
	case "form":
		var err error
		field, ok, err = authorizedFormOption(ctx, form, fieldName)
		if err != nil {
			return nil, err
		}
	case "filter":
		if filter != nil {
			for _, f := range filter.Fields {
				if pageconfig.FieldMatches(f.Field, fieldName) {
					if !access.CanView(ctx, f.Field) {
						return nil, access.FieldForbidden()
					}
					field, ok = f.Field, hasOptionSource(f.Field)
					break
				}
			}
		}
	case "inline":
		if column := pageconfig.EditableGridColumn(page, fieldName); column != nil {
			if !access.CanEditGridField(ctx, form, column) ||
				!access.PageUpdateAllowed(ctx, page) {
				return nil, access.FieldForbidden()
			}
			field, ok = column.Field, hasOptionSource(column.Field)
			if !ok {
				if inline := pageconfig.InlineFormField(form, column); inline != nil {
					field, ok = inline.Field, hasOptionSource(inline.Field)
				}
			}
		}
	default:
		// 旧请求未指定用途时沿用原查找顺序，并检查所有同名权限声明。
		root, _, _ := strings.Cut(fieldName, ".")
		if !access.QueryFieldVisible(ctx, permissions, root) {
			return nil, access.FieldForbidden()
		}
		field, ok = findOptionSourceField(page, fieldName)
	}
	return PageOptionsByField(ctx, page, field, ok, params)
}

// PageOptionsByField 读取声明为 table 来源的动态选项。
func PageOptionsByField(ctx context.Context, page any, field pageconfig.Field, ok bool, params map[string]any) (*dto.OptionsOutput, error) {
	if !ok {
		return &dto.OptionsOutput{Options: pageconfig.Options{}}, nil
	}

	value, ok := field.Props["source"].(map[string]any)
	if !ok || gconv.String(value["type"]) != "table" {
		return &dto.OptionsOutput{Options: pageconfig.Options{}}, nil
	}

	table := gconv.String(value["table"])
	valueField := gconv.String(value["valueField"])
	labelField := gconv.String(value["labelField"])
	if table == "" || valueField == "" || labelField == "" {
		return &dto.OptionsOutput{Options: pageconfig.Options{}}, nil
	}

	db := source.ReadDatabase(page)
	if group := gconv.String(value["group"]); group != "" {
		db = source.Database(page, nil, group)
	}
	model, err := source.ApplyScope(ctx, page, pageconfig.ModelScope{Table: table, Operation: pageconfig.ModelRead}, db.Model(table).Safe().Ctx(ctx))
	if err != nil {
		return nil, err
	}
	model = model.Fields(valueField, labelField)
	if dependency, ok := field.Props["dependsOn"].(map[string]any); ok {
		parentField := gconv.String(dependency["field"])
		parentValue := params[pageconfig.ClientFieldName(parentField)]
		if parentValue == nil || parentValue == "" {
			return &dto.OptionsOutput{Options: pageconfig.Options{}}, nil
		}
		foreignKey := gconv.String(dependency["foreignKey"])
		if foreignKey == "" {
			foreignKey = parentField
		}
		model = model.Where(foreignKey, parentValue)
	}
	if keyword := gconv.String(params["keyword"]); keyword != "" {
		model = model.WhereLike(labelField, "%"+keyword+"%")
	}

	orderBy := gconv.String(value["orderBy"])
	if orderBy == "" {
		orderBy = labelField
	}
	switch gconv.String(value["orderDir"]) {
	case "desc", "descending":
		model = model.OrderDesc(orderBy)
	default:
		model = model.OrderAsc(orderBy)
	}
	if limit := OptionLimit(ctx, field, params); limit > 0 {
		model = model.Limit(limit)
	}

	records, err := model.All()
	if err != nil {
		return nil, err
	}

	options := make(pageconfig.Options, 0, len(records))
	for _, record := range records {
		optionValue, valueOk := record[valueField]
		label, labelOk := record[labelField]
		if !valueOk || !labelOk {
			continue
		}
		options = append(options, pageconfig.Option{
			Value: optionValue.Val(),
			Label: gconv.String(label.Val()),
		})
	}
	return &dto.OptionsOutput{Options: options}, nil
}

// OptionLimit 计算动态选项的服务端上限。
func OptionLimit(ctx context.Context, field pageconfig.Field, params map[string]any) int {
	maximum := source.ConfiguredLimit(ctx, "adminx.select.maxLimit", source.DefaultMaxOptionLimit)
	if limit := gconv.Int(params["limit"]); limit > 0 {
		return source.BoundedLimit(limit, maximum, maximum)
	}
	if limit := gconv.Int(field.Props["limit"]); limit > 0 {
		return source.BoundedLimit(limit, maximum, maximum)
	}
	if gconv.Bool(field.Props["searchable"]) || gconv.Bool(field.Props["remote"]) {
		return source.BoundedLimit(source.ConfiguredLimit(ctx, "adminx.select.defaultLimit", DefaultSearchableOptionLimit), DefaultSearchableOptionLimit, maximum)
	}
	return maximum
}

func findOptionSourceField(page pageconfig.Page, fieldName string) (pageconfig.Field, bool) {
	if field, ok := findNestedOptionSourceField(page, fieldName); ok {
		return field, true
	}
	if filter := page.Filter(); filter != nil {
		for _, field := range filter.Fields {
			if (pageconfig.ClientFieldName(field.Name) == fieldName || field.Name == fieldName) && hasOptionSource(field.Field) {
				return field.Field, true
			}
		}
	}
	if form := page.Form(); form != nil {
		for _, field := range form.Fields {
			if (pageconfig.ClientFieldName(field.Name) == fieldName || field.Name == fieldName) && hasOptionSource(field.Field) {
				return field.Field, true
			}
		}
	}
	if grid := page.Grid(); grid != nil {
		for _, field := range grid.Columns {
			if (pageconfig.ClientFieldName(field.Name) == fieldName || field.Name == fieldName) && hasOptionSource(field.Field) {
				return field.Field, true
			}
		}
	}
	return pageconfig.Field{}, false
}

func findNestedOptionSourceField(page pageconfig.Page, fieldName string) (pageconfig.Field, bool) {
	if !strings.Contains(fieldName, ".") {
		return pageconfig.Field{}, false
	}
	return findFormOptionSourceField(page.Form(), fieldName)
}

func findFormOptionSourceField(form *pageconfig.Form, fieldName string) (pageconfig.Field, bool) {
	return findFormOptionPath(form, fieldName)
}

func authorizedFormOption(ctx context.Context, form *pageconfig.Form, fieldName string) (pageconfig.Field, bool, error) {
	root, _, _ := strings.Cut(fieldName, ".")
	for _, field := range access.FormPermissionFields(form) {
		if pageconfig.FieldMatches(field, root) && !access.CanView(ctx, field) {
			return pageconfig.Field{}, false, access.FieldForbidden()
		}
	}
	field, ok := findFormOptionPath(form, fieldName)
	return field, ok, nil
}

// FormOptions 读取独立表单页面的动态选项。
func FormOptions(ctx context.Context, page any, configured *pageconfig.Form, fieldName string, params map[string]any) (pageconfig.Options, error) {
	ctx = access.WithFieldAuthorization(ctx)
	field, ok, err := authorizedFormOption(ctx, configured, fieldName)
	if err != nil {
		return nil, err
	}
	result, err := PageOptionsByField(ctx, page, field, ok, params)
	if err != nil {
		return nil, err
	}
	return result.Options, nil
}

func findFormOptionPath(form *pageconfig.Form, fieldName string) (pageconfig.Field, bool) {
	if form == nil {
		return pageconfig.Field{}, false
	}
	fields := make([]pageconfig.Field, 0, len(form.Fields))
	for _, field := range form.Fields {
		fields = append(fields, field.Field)
	}
	parts := strings.Split(fieldName, ".")
	for index, part := range parts {
		if part == "" {
			return pageconfig.Field{}, false
		}
		var matched *pageconfig.Field
		for i := range fields {
			if fields[i].Name == part || pageconfig.ClientFieldName(fields[i].Name) == part {
				matched = &fields[i]
				break
			}
		}
		if matched == nil {
			return pageconfig.Field{}, false
		}
		if index == len(parts)-1 {
			return *matched, hasOptionSource(*matched)
		}
		switch matched.Type {
		case pageconfig.FormFieldTable, pageconfig.FormFieldEmbeds, pageconfig.FormFieldHasMany, pageconfig.FormFieldHasOne:
			fields = nestedOptionFields(matched.Props)
		default:
			return pageconfig.Field{}, false
		}
	}
	return pageconfig.Field{}, false
}

func nestedOptionFields(props map[string]any) []pageconfig.Field {
	raw, ok := props["columns"]
	if !ok {
		raw = props["fields"]
	}
	items, ok := raw.([]map[string]any)
	if !ok {
		if anyItems, anyOk := raw.([]any); anyOk {
			items = make([]map[string]any, 0, len(anyItems))
			for _, item := range anyItems {
				if m, mOk := item.(map[string]any); mOk {
					items = append(items, m)
				}
			}
		}
	}
	fields := make([]pageconfig.Field, 0, len(items))
	for _, item := range items {
		name := gconv.String(item["name"])
		if name == "" {
			continue
		}
		field := pageconfig.NewField(name, gconv.String(item["label"]))
		field.Type = gconv.String(item["type"])
		if itemProps, ok := item["props"].(map[string]any); ok {
			field.Props = itemProps
		}
		fields = append(fields, field)
	}
	return fields
}

func hasOptionSource(field pageconfig.Field) bool {
	_, ok := field.Props["source"]
	return ok
}
