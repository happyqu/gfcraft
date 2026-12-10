package fields

func (f *FilterText) Equal() *FilterText      { f.field.SetOperator("eq"); return f }
func (f *FilterText) Like() *FilterText       { f.field.SetOperator("like"); return f }
func (f *FilterText) StartsWith() *FilterText { f.field.SetOperator("starts_with"); return f }
func (f *FilterText) Column(column string) *FilterText {
	f.field.SetColumn(column)
	return f
}

func (f *FilterNumber) Equal() *FilterNumber   { f.field.SetOperator("eq"); return f }
func (f *FilterNumber) Between() *FilterNumber { f.field.SetOperator("between"); return f }
func (f *FilterNumber) Column(column string) *FilterNumber {
	f.field.SetColumn(column)
	return f
}
