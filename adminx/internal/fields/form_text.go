package fields

func (f *FormText) Required() *FormText               { f.field.SetRequired(); return f }
func (f *FormText) Default(value any) *FormText       { f.field.SetDefault(value); return f }
func (f *FormText) Help(text string) *FormText        { f.field.SetHelp(text); return f }
func (f *FormText) Placeholder(text string) *FormText { f.field.SetPlaceholder(text); return f }
func (f *FormText) Readonly() *FormText               { f.field.SetReadonly(); return f }
func (f *FormText) Disabled() *FormText               { f.field.SetDisabled(); return f }
func (f *FormText) Rule(name string, value any, message string) *FormText {
	f.field.AddRule(name, value, message)
	return f
}
func (f *FormText) Regex(pattern, message string) *FormText {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormText) UniqueValue(message ...string) *FormText {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormText) OptimisticLock(message ...string) *FormText {
	f.field.SetOptimisticLock(message...)
	return f
}
func (f *FormText) VisibleWhen(field, operator string, value any) *FormText {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormTextarea) Required() *FormTextarea         { f.field.SetRequired(); return f }
func (f *FormTextarea) Default(value any) *FormTextarea { f.field.SetDefault(value); return f }
func (f *FormTextarea) Help(text string) *FormTextarea  { f.field.SetHelp(text); return f }
func (f *FormTextarea) Placeholder(text string) *FormTextarea {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormTextarea) Readonly() *FormTextarea { f.field.SetReadonly(); return f }
func (f *FormTextarea) Disabled() *FormTextarea { f.field.SetDisabled(); return f }
func (f *FormTextarea) Regex(pattern, message string) *FormTextarea {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormTextarea) UniqueValue(message ...string) *FormTextarea {
	f.field.SetUniqueValue(message...)
	return f
}

func (f *FormNumber) Required() *FormNumber         { f.field.SetRequired(); return f }
func (f *FormNumber) Default(value any) *FormNumber { f.field.SetDefault(value); return f }
func (f *FormNumber) Help(text string) *FormNumber  { f.field.SetHelp(text); return f }
func (f *FormNumber) Placeholder(text string) *FormNumber {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormNumber) Readonly() *FormNumber { f.field.SetReadonly(); return f }
func (f *FormNumber) Disabled() *FormNumber { f.field.SetDisabled(); return f }
func (f *FormNumber) Rule(name string, value any, message string) *FormNumber {
	f.field.AddRule(name, value, message)
	if name == "min" {
		f.field.SetProp("min", value)
	}
	return f
}
func (f *FormNumber) Regex(pattern, message string) *FormNumber {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormNumber) UniqueValue(message ...string) *FormNumber {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormNumber) OptimisticLock(message ...string) *FormNumber {
	f.field.SetOptimisticLock(message...)
	return f
}
func (f *FormNumber) VisibleWhen(field, operator string, value any) *FormNumber {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
