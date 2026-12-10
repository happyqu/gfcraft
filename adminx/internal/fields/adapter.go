package fields

// FieldAccess 允许已有权限码或任意一个已有后台角色通过字段校验。显式传入空规则时拒绝访问。
type FieldAccess struct {
	Permission string
	Roles      []string
}

type FormField interface {
	SetViewAccess(access FieldAccess)
	SetWriteAccess(access FieldAccess)
	SetType(fieldType string)
	SetProp(key string, value any)
	SetOptions(options any)
	SetSource(table, valueField, labelField string)
	SetDependency(parentField string, foreignKey ...string)
	SetSourceOrder(field, direction string)
	SetSearchable()
	SetRemote()
	SetClearable(enabled ...bool)
	SetLimit(limit int)
	SetCropperEnabled(enabled ...bool)
	SetCropperAspectRatio(value float64)
	SetCropperViewMode(value int)
	SetCropperOutput(width, height int)
	SetCropperProp(key string, value any)
	SetDefault(value any)
	SetDisplayFormatter(formatter func(value any) string)
	SetRequired()
	SetHelp(text string)
	SetPlaceholder(text string)
	SetReadonly()
	SetDisabled()
	AddRule(name string, value any, message string)
	SetRegex(pattern, message string)
	SetUniqueName()
	SetUniqueValue(message ...string)
	SetOptimisticLock(message ...string)
	SetRemovable()
	AddVisibleWhen(field, operator string, value any)
}

type FilterField interface {
	SetFilterAccess(access FieldAccess)
	SetDefault(value any)
	SetPlaceholder(value string)
	SetHelp(value string)
	SetType(fieldType string)
	SetColumn(column string)
	SetOperator(operator string)
	SetProp(key string, value any)
	SetOptions(options any)
	SetSource(table, valueField, labelField string)
	SetDependency(parentField string, foreignKey ...string)
	SetSourceOrder(field, direction string)
	SetSearchable()
	SetRemote()
	SetClearable(enabled ...bool)
	SetLimit(limit int)
	SetDefaultRangeParams()
	SetRangeParams(startParam, endParam string)
}
