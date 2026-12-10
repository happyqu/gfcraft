package fields

func (f *FilterSwitch) Equal() *FilterSwitch { f.field.SetOperator("eq"); return f }
func (f *FilterSwitch) Column(column string) *FilterSwitch {
	f.field.SetColumn(column)
	return f
}
func (f *FilterSwitch) ActiveValue(value any) *FilterSwitch {
	f.field.SetProp("activeValue", value)
	return f
}
func (f *FilterSwitch) InactiveValue(value any) *FilterSwitch {
	f.field.SetProp("inactiveValue", value)
	return f
}
func (f *FilterSwitch) ActiveText(text string) *FilterSwitch {
	f.field.SetProp("activeText", text)
	return f
}
func (f *FilterSwitch) InactiveText(text string) *FilterSwitch {
	f.field.SetProp("inactiveText", text)
	return f
}
