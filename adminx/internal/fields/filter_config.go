package fields

func (f *FilterText) Default(value any) *FilterText        { f.field.SetDefault(value); return f }
func (f *FilterText) Placeholder(value string) *FilterText { f.field.SetPlaceholder(value); return f }
func (f *FilterText) Help(value string) *FilterText        { f.field.SetHelp(value); return f }
func (f *FilterText) NotEqual() *FilterText                { f.field.SetOperator("ne"); return f }
func (f *FilterText) Gt() *FilterText                      { f.field.SetOperator("gt"); return f }
func (f *FilterText) Gte() *FilterText                     { f.field.SetOperator("gte"); return f }
func (f *FilterText) Lt() *FilterText                      { f.field.SetOperator("lt"); return f }
func (f *FilterText) Lte() *FilterText                     { f.field.SetOperator("lte"); return f }

func (f *FilterNumber) Default(value any) *FilterNumber { f.field.SetDefault(value); return f }
func (f *FilterNumber) Placeholder(value string) *FilterNumber {
	f.field.SetPlaceholder(value)
	return f
}
func (f *FilterNumber) Help(value string) *FilterNumber { f.field.SetHelp(value); return f }
func (f *FilterNumber) NotEqual() *FilterNumber         { f.field.SetOperator("ne"); return f }
func (f *FilterNumber) Gt() *FilterNumber               { f.field.SetOperator("gt"); return f }
func (f *FilterNumber) Gte() *FilterNumber              { f.field.SetOperator("gte"); return f }
func (f *FilterNumber) Lt() *FilterNumber               { f.field.SetOperator("lt"); return f }
func (f *FilterNumber) Lte() *FilterNumber              { f.field.SetOperator("lte"); return f }

func (f *FilterSelect) Default(value any) *FilterSelect { f.field.SetDefault(value); return f }
func (f *FilterSelect) Placeholder(value string) *FilterSelect {
	f.field.SetPlaceholder(value)
	return f
}
func (f *FilterSelect) Help(value string) *FilterSelect { f.field.SetHelp(value); return f }
func (f *FilterSelect) NotEqual() *FilterSelect         { f.field.SetOperator("ne"); return f }
func (f *FilterSelect) Gt() *FilterSelect               { f.field.SetOperator("gt"); return f }
func (f *FilterSelect) Gte() *FilterSelect              { f.field.SetOperator("gte"); return f }
func (f *FilterSelect) Lt() *FilterSelect               { f.field.SetOperator("lt"); return f }
func (f *FilterSelect) Lte() *FilterSelect              { f.field.SetOperator("lte"); return f }

func (f *FilterSwitch) Default(value any) *FilterSwitch { f.field.SetDefault(value); return f }
func (f *FilterSwitch) Placeholder(value string) *FilterSwitch {
	f.field.SetPlaceholder(value)
	return f
}
func (f *FilterSwitch) Help(value string) *FilterSwitch { f.field.SetHelp(value); return f }
func (f *FilterSwitch) NotEqual() *FilterSwitch         { f.field.SetOperator("ne"); return f }
func (f *FilterSwitch) Gt() *FilterSwitch               { f.field.SetOperator("gt"); return f }
func (f *FilterSwitch) Gte() *FilterSwitch              { f.field.SetOperator("gte"); return f }
func (f *FilterSwitch) Lt() *FilterSwitch               { f.field.SetOperator("lt"); return f }
func (f *FilterSwitch) Lte() *FilterSwitch              { f.field.SetOperator("lte"); return f }

func (f *FilterDate) Default(value any) *FilterDate        { f.field.SetDefault(value); return f }
func (f *FilterDate) Placeholder(value string) *FilterDate { f.field.SetPlaceholder(value); return f }
func (f *FilterDate) Help(value string) *FilterDate        { f.field.SetHelp(value); return f }
func (f *FilterDate) NotEqual() *FilterDate                { f.field.SetOperator("ne"); return f }
func (f *FilterDate) Gt() *FilterDate                      { f.field.SetOperator("gt"); return f }
func (f *FilterDate) Gte() *FilterDate                     { f.field.SetOperator("gte"); return f }
func (f *FilterDate) Lt() *FilterDate                      { f.field.SetOperator("lt"); return f }
func (f *FilterDate) Lte() *FilterDate                     { f.field.SetOperator("lte"); return f }

func (f *FilterDateRange) Default(value any) *FilterDateRange { f.field.SetDefault(value); return f }
func (f *FilterDateRange) Placeholder(value string) *FilterDateRange {
	f.field.SetPlaceholder(value)
	return f
}
func (f *FilterDateRange) Help(value string) *FilterDateRange { f.field.SetHelp(value); return f }

func (f *FilterText) EndsWith() *FilterText  { f.field.SetOperator("ends_with"); return f }
func (f *FilterSelect) NotIn() *FilterSelect { f.field.SetOperator("not_in"); return f.Multiple() }
func (f *FilterNumber) RangeParams(start, end string) *FilterNumber {
	f.field.SetRangeParams(start, end)
	return f
}
func (f *FilterDate) RangeParams(start, end string) *FilterDate {
	f.field.SetRangeParams(start, end)
	return f
}
