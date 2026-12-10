package fields

func (f *FormTag) Required() *FormTag         { f.field.SetRequired(); return f }
func (f *FormTag) Default(value any) *FormTag { f.field.SetDefault(value); return f }
func (f *FormTag) Help(text string) *FormTag  { f.field.SetHelp(text); return f }
func (f *FormTag) Placeholder(text string) *FormTag {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormTag) Disabled() *FormTag { f.field.SetDisabled(); return f }
func (f *FormTag) Regex(pattern, message string) *FormTag {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormTag) UniqueValue(message ...string) *FormTag {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormTag) Separator(separator string) *FormTag {
	f.field.SetProp("separator", separator)
	return f
}
func (f *FormTag) VisibleWhen(field, operator string, value any) *FormTag {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
