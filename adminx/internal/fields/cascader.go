package fields

type FormCascader struct{ field FormField }
type FilterCascader struct{ field FilterField }

func NewFormCascader(field FormField) *FormCascader       { return &FormCascader{field: field} }
func NewFilterCascader(field FilterField) *FilterCascader { return &FilterCascader{field: field} }

func cascaderEnabled(enabled []bool) bool { return len(enabled) == 0 || enabled[0] }

func (f *FormCascader) Options(options any) *FormCascader { f.field.SetOptions(options); return f }
func (f *FormCascader) Multiple(enabled ...bool) *FormCascader {
	f.field.SetProp("multiple", cascaderEnabled(enabled))
	return f
}
func (f *FormCascader) CheckStrictly(enabled ...bool) *FormCascader {
	f.field.SetProp("checkStrictly", cascaderEnabled(enabled))
	return f
}
func (f *FormCascader) Filterable(enabled ...bool) *FormCascader {
	f.field.SetProp("filterable", cascaderEnabled(enabled))
	return f
}
func (f *FormCascader) ShowAllLevels(enabled ...bool) *FormCascader {
	f.field.SetProp("showAllLevels", cascaderEnabled(enabled))
	return f
}
func (f *FormCascader) Clearable(enabled ...bool) *FormCascader {
	f.field.SetClearable(enabled...)
	return f
}
func (f *FormCascader) Required() *FormCascader               { f.field.SetRequired(); return f }
func (f *FormCascader) Default(value any) *FormCascader       { f.field.SetDefault(value); return f }
func (f *FormCascader) Placeholder(text string) *FormCascader { f.field.SetPlaceholder(text); return f }
func (f *FormCascader) Help(text string) *FormCascader        { f.field.SetHelp(text); return f }
func (f *FormCascader) Disabled() *FormCascader               { f.field.SetDisabled(); return f }
func (f *FormCascader) VisibleWhen(field, operator string, value any) *FormCascader {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FilterCascader) Options(options any) *FilterCascader { f.field.SetOptions(options); return f }
func (f *FilterCascader) Multiple(enabled ...bool) *FilterCascader {
	multiple := cascaderEnabled(enabled)
	f.field.SetProp("multiple", multiple)
	if multiple {
		f.field.SetOperator("in")
	} else {
		f.field.SetOperator("eq")
	}
	return f
}
func (f *FilterCascader) CheckStrictly(enabled ...bool) *FilterCascader {
	f.field.SetProp("checkStrictly", cascaderEnabled(enabled))
	return f
}
func (f *FilterCascader) Filterable(enabled ...bool) *FilterCascader {
	f.field.SetProp("filterable", cascaderEnabled(enabled))
	return f
}
func (f *FilterCascader) ShowAllLevels(enabled ...bool) *FilterCascader {
	f.field.SetProp("showAllLevels", cascaderEnabled(enabled))
	return f
}
func (f *FilterCascader) Clearable(enabled ...bool) *FilterCascader {
	f.field.SetClearable(enabled...)
	return f
}
func (f *FilterCascader) Column(column string) *FilterCascader { f.field.SetColumn(column); return f }
func (f *FilterCascader) Default(value any) *FilterCascader    { f.field.SetDefault(value); return f }
func (f *FilterCascader) Placeholder(text string) *FilterCascader {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FilterCascader) Help(text string) *FilterCascader { f.field.SetHelp(text); return f }
