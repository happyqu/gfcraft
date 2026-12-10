package fields

// ---------------------------------------------------------------------------
// FormKeyValue
// ---------------------------------------------------------------------------

type FormKeyValue struct{ field FormField }

func NewFormKeyValue(field FormField) *FormKeyValue { return &FormKeyValue{field: field} }

func (f *FormKeyValue) Required() *FormKeyValue         { f.field.SetRequired(); return f }
func (f *FormKeyValue) Default(value any) *FormKeyValue { f.field.SetDefault(value); return f }
func (f *FormKeyValue) Help(text string) *FormKeyValue  { f.field.SetHelp(text); return f }
func (f *FormKeyValue) Disabled() *FormKeyValue         { f.field.SetDisabled(); return f }
func (f *FormKeyValue) Rule(name string, value any, message string) *FormKeyValue {
	f.field.AddRule(name, value, message)
	return f
}
func (f *FormKeyValue) KeyLabel(label string) *FormKeyValue {
	f.field.SetProp("keyLabel", label)
	return f
}
func (f *FormKeyValue) ValueLabel(label string) *FormKeyValue {
	f.field.SetProp("valueLabel", label)
	return f
}
func (f *FormKeyValue) VisibleWhen(field, operator string, value any) *FormKeyValue {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

// ---------------------------------------------------------------------------
// FormList
// ---------------------------------------------------------------------------

type FormList struct{ field FormField }

func NewFormList(field FormField) *FormList { return &FormList{field: field} }

func (f *FormList) Required() *FormList         { f.field.SetRequired(); return f }
func (f *FormList) Default(value any) *FormList { f.field.SetDefault(value); return f }
func (f *FormList) Help(text string) *FormList  { f.field.SetHelp(text); return f }
func (f *FormList) Disabled() *FormList         { f.field.SetDisabled(); return f }
func (f *FormList) Min(min int) *FormList {
	f.field.SetProp("min", min)
	return f
}
func (f *FormList) Max(max int) *FormList {
	f.field.SetProp("max", max)
	return f
}
func (f *FormList) VisibleWhen(field, operator string, value any) *FormList {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
