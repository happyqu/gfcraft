package fields

func (f *FormArea) Required() *FormArea         { f.field.SetRequired(); return f }
func (f *FormArea) Default(value any) *FormArea { f.field.SetDefault(value); return f }
func (f *FormArea) Help(text string) *FormArea  { f.field.SetHelp(text); return f }
func (f *FormArea) Placeholder(text string) *FormArea {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormArea) Disabled() *FormArea { f.field.SetDisabled(); return f }
func (f *FormArea) Clearable(enabled ...bool) *FormArea {
	f.field.SetClearable(enabled...)
	return f
}
func (f *FormArea) VisibleWhen(field, operator string, value any) *FormArea {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
