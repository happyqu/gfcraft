package pageconfig

import "strings"

type Detail struct {
	Fields    []*DetailField
	ViewValue *ExternalView
}

func NewDetail() *Detail {
	return &Detail{}
}

func NewDetailFromGridAndForm(grid *Grid, form *Form) *Detail {
	detail := NewDetail()
	seen := map[string]*DetailField{}
	if grid != nil {
		restricted := map[string][]Field{}
		for _, column := range grid.Columns {
			field := GridColumnField(column)
			detail.addField(field, seen)
			if field.ViewAccessRule != nil {
				key := strings.ToLower(FieldColumn(field))
				restricted[key] = append(restricted[key], field)
			}
		}
		// Generated detail inherits view rules from other grid aliases of the same source.
		for _, column := range grid.Columns {
			field := GridColumnField(column)
			for _, other := range restricted[strings.ToLower(FieldColumn(field))] {
				if field.Name != other.Name {
					other.Name = field.Name
					detail.addField(other, seen)
				}
			}
		}
	}
	if form != nil {
		for _, field := range form.Fields {
			detail.addField(field.Field, seen)
		}
	}
	return detail
}

func (d *Detail) Field(name string, label ...string) *DetailField {
	field := &DetailField{Field: newField(name, label...)}
	d.Fields = append(d.Fields, field)
	return field
}

func (d *Detail) Divider(title ...string) *DetailField {
	field := &DetailField{Field: newDividerField(len(d.Fields)+1, title...)}
	d.Fields = append(d.Fields, field)
	return field
}

func (d *Detail) External(path string) *ExternalView {
	d.ViewValue = NewExternalView(path)
	return d.ViewValue
}

func (d *Detail) Iframe(path string) *ExternalView {
	return d.External(path).WithTarget(LinkTargetIframe)
}

func (d *Detail) addField(field Field, seen map[string]*DetailField) {
	detail := seen[field.Name]
	if detail == nil {
		detail = &DetailField{Field: field}
		detail.ViewAccessRule, detail.WriteAccessRule = nil, nil
		detail.InheritedViewRules = nil
		seen[field.Name] = detail
		d.Fields = append(d.Fields, detail)
	}
	if field.ViewAccessRule != nil {
		// 同名字段须满足所有来源的查看规则，修改权限只补充各自来源的查看授权。
		detail.InheritedViewRules = append(detail.InheritedViewRules, FieldViewRule{View: *field.ViewAccessRule, Write: field.WriteAccessRule})
	}
}

type DetailField struct {
	Field
}

// ViewAccess 配置详情字段的查看权限。
func (f *DetailField) ViewAccess(access FieldAccess) *DetailField {
	f.Field.setViewAccess(access)
	return f
}

func (f *DetailField) Image() *DetailField {
	f.setType(DetailFieldImage)
	return f
}

func (f *DetailField) Link() *DetailField {
	f.setType(DetailFieldLink)
	return f
}

func (f *DetailField) Using(options Options) *DetailField {
	f.setOptions(options)
	return f
}

func (f *DetailField) Help(text string) *DetailField {
	f.Field.Help = text
	return f
}
