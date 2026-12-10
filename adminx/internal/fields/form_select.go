package fields

func (f *FormSelect) Options(options any) *FormSelect { f.field.SetOptions(options); return f }
func (f *FormSelect) From(table, valueField, labelField string) *FormSelect {
	f.field.SetSource(table, valueField, labelField)
	return f
}
func (f *FormSelect) DependsOn(parentField string, foreignKey ...string) *FormSelect {
	f.field.SetDependency(parentField, foreignKey...)
	return f
}
func (f *FormSelect) OrderBy(field, direction string) *FormSelect {
	f.field.SetSourceOrder(field, direction)
	return f
}
func (f *FormSelect) Searchable() *FormSelect { f.field.SetSearchable(); return f }
func (f *FormSelect) Remote() *FormSelect     { f.field.SetRemote(); return f }
func (f *FormSelect) Multiple() *FormSelect   { f.field.SetType("multi_select"); return f }
func (f *FormSelect) Clearable(enabled ...bool) *FormSelect {
	f.field.SetClearable(enabled...)
	return f
}

// ClearTo 启用清除按钮，并将指定值视为未选择。
func (f *FormSelect) ClearTo(value any) *FormSelect {
	f.field.SetClearable()
	f.field.SetProp("emptyValues", []any{"", nil, value})
	f.field.SetProp("valueOnClear", value)
	return f
}

func (f *FormSelect) Limit(limit int) *FormSelect   { f.field.SetLimit(limit); return f }
func (f *FormSelect) Required() *FormSelect         { f.field.SetRequired(); return f }
func (f *FormSelect) Default(value any) *FormSelect { f.field.SetDefault(value); return f }
func (f *FormSelect) Help(text string) *FormSelect  { f.field.SetHelp(text); return f }
func (f *FormSelect) Placeholder(text string) *FormSelect {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormSelect) Disabled() *FormSelect { f.field.SetDisabled(); return f }
func (f *FormSelect) Regex(pattern, message string) *FormSelect {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormSelect) UniqueValue(message ...string) *FormSelect {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormSelect) VisibleWhen(field, operator string, value any) *FormSelect {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormTransfer) Options(options any) *FormTransfer { f.field.SetOptions(options); return f }
func (f *FormTransfer) From(table, valueField, labelField string) *FormTransfer {
	f.field.SetSource(table, valueField, labelField)
	return f
}
func (f *FormTransfer) DependsOn(parentField string, foreignKey ...string) *FormTransfer {
	f.field.SetDependency(parentField, foreignKey...)
	return f
}
func (f *FormTransfer) OrderBy(field, direction string) *FormTransfer {
	f.field.SetSourceOrder(field, direction)
	return f
}
func (f *FormTransfer) Searchable() *FormTransfer { f.field.SetSearchable(); return f }
func (f *FormTransfer) Remote() *FormTransfer     { f.field.SetRemote(); return f }
func (f *FormTransfer) Limit(limit int) *FormTransfer {
	f.field.SetLimit(limit)
	return f
}
func (f *FormTransfer) Titles(left, right string) *FormTransfer {
	f.field.SetProp("titles", []string{left, right})
	return f
}
func (f *FormTransfer) ButtonTexts(left, right string) *FormTransfer {
	f.field.SetProp("buttonTexts", []string{left, right})
	return f
}
func (f *FormTransfer) Filterable(enabled ...bool) *FormTransfer {
	value := true
	if len(enabled) > 0 {
		value = enabled[0]
	}
	f.field.SetProp("filterable", value)
	return f
}
func (f *FormTransfer) FilterPlaceholder(text string) *FormTransfer {
	f.field.SetProp("filterPlaceholder", text)
	return f
}
func (f *FormTransfer) TargetOrder(value string) *FormTransfer {
	f.field.SetProp("targetOrder", value)
	return f
}
func (f *FormTransfer) Required() *FormTransfer         { f.field.SetRequired(); return f }
func (f *FormTransfer) Default(value any) *FormTransfer { f.field.SetDefault(value); return f }
func (f *FormTransfer) Help(text string) *FormTransfer  { f.field.SetHelp(text); return f }
func (f *FormTransfer) Disabled() *FormTransfer         { f.field.SetDisabled(); return f }
func (f *FormTransfer) VisibleWhen(field, operator string, value any) *FormTransfer {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormOptions) Options(options any) *FormOptions { f.field.SetOptions(options); return f }
func (f *FormOptions) From(table, valueField, labelField string) *FormOptions {
	f.field.SetSource(table, valueField, labelField)
	return f
}
func (f *FormOptions) Required() *FormOptions         { f.field.SetRequired(); return f }
func (f *FormOptions) Default(value any) *FormOptions { f.field.SetDefault(value); return f }
func (f *FormOptions) Help(text string) *FormOptions  { f.field.SetHelp(text); return f }
func (f *FormOptions) Placeholder(text string) *FormOptions {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormOptions) Disabled() *FormOptions { f.field.SetDisabled(); return f }
func (f *FormOptions) Regex(pattern, message string) *FormOptions {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormOptions) CheckAll(enabled ...bool) *FormOptions {
	value := true
	if len(enabled) > 0 {
		value = enabled[0]
	}
	f.field.SetProp("checkAll", value)
	return f
}
func (f *FormOptions) UniqueValue(message ...string) *FormOptions {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormOptions) VisibleWhen(field, operator string, value any) *FormOptions {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
