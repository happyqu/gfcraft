package fields

func (f *FilterDate) Equal() *FilterDate   { f.field.SetOperator("eq"); return f }
func (f *FilterDate) Between() *FilterDate { f.field.SetOperator("between"); return f }
func (f *FilterDate) Format(format string) *FilterDate {
	f.field.SetProp("format", phpToElementFormat(format))
	return f
}
func (f *FilterDate) Column(column string) *FilterDate {
	f.field.SetColumn(column)
	return f
}

func (f *FilterDateRange) RangeParams(startParam, endParam string) *FilterDateRange {
	f.field.SetRangeParams(startParam, endParam)
	return f
}

func (f *FilterDateRange) Format(format string) *FilterDateRange {
	f.field.SetProp("format", phpToElementFormat(format))
	return f
}

func (f *FilterDateRange) Column(column string) *FilterDateRange {
	f.field.SetColumn(column)
	return f
}
