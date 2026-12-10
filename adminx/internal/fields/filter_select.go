package fields

func (f *FilterSelect) Equal() *FilterSelect              { f.field.SetOperator("eq"); return f }
func (f *FilterSelect) In() *FilterSelect                 { f.field.SetOperator("in"); return f.Multiple() }
func (f *FilterSelect) Options(options any) *FilterSelect { f.field.SetOptions(options); return f }
func (f *FilterSelect) Column(column string) *FilterSelect {
	f.field.SetColumn(column)
	return f
}
func (f *FilterSelect) From(table, valueField, labelField string) *FilterSelect {
	f.field.SetSource(table, valueField, labelField)
	return f
}
func (f *FilterSelect) DependsOn(parentField string, foreignKey ...string) *FilterSelect {
	f.field.SetDependency(parentField, foreignKey...)
	return f
}
func (f *FilterSelect) OrderBy(field, direction string) *FilterSelect {
	f.field.SetSourceOrder(field, direction)
	return f
}
func (f *FilterSelect) Searchable() *FilterSelect { f.field.SetSearchable(); return f }
func (f *FilterSelect) Remote() *FilterSelect     { f.field.SetRemote(); return f }
func (f *FilterSelect) Multiple() *FilterSelect   { f.field.SetType("multi_select"); return f }
func (f *FilterSelect) Clearable(enabled ...bool) *FilterSelect {
	f.field.SetClearable(enabled...)
	return f
}
func (f *FilterSelect) Limit(limit int) *FilterSelect { f.field.SetLimit(limit); return f }
