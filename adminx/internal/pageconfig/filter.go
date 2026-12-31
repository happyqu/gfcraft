package pageconfig

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/fields"

	"github.com/gogf/gf/v2/database/gdb"
)

const (
	FilterEqual      = "eq"
	FilterNotEqual   = "ne"
	FilterLike       = "like"
	FilterStartsWith = "starts_with"
	FilterEndsWith   = "ends_with"
	FilterGt         = "gt"
	FilterGte        = "gte"
	FilterLt         = "lt"
	FilterLte        = "lte"
	FilterBetween    = "between"
	FilterIn         = "in"
	FilterNotIn      = "not_in"
	FilterCustom     = "custom"
)

type Filter struct {
	Fields      []*FilterField
	Scopes      []*FilterScope
	Expanded    bool
	ColumnCount int
}

type FilterScope struct {
	Name    string
	Label   string
	Handler FilterScopeFunc
}

type FilterScopeFunc func(context.Context, *gdb.Model) (*gdb.Model, error)

func (f *Filter) Expand(enabled ...bool) *Filter { f.Expanded = actionEnabled(enabled); return f }
func (f *Filter) Columns(count int) *Filter {
	if count < 1 {
		count = 1
	}
	if count > 4 {
		count = 4
	}
	f.ColumnCount = count
	return f
}
func (f *Filter) Scope(name, label string, handler FilterScopeFunc) *Filter {
	f.Scopes = append(f.Scopes, &FilterScope{Name: name, Label: label, Handler: handler})
	return f
}

func NewFilter() *Filter {
	return &Filter{}
}

func (f *Filter) Text(name string, label ...string) *fields.FilterText {
	return fields.NewFilterText(f.add(name, FilterLike, label...))
}

func (f *Filter) Number(name string, label ...string) *fields.FilterNumber {
	field := f.add(name, FilterEqual, label...)
	field.setType(FilterFieldNumber)
	return fields.NewFilterNumber(field)
}

func (f *Filter) Select(name string, label ...string) *fields.FilterSelect {
	field := f.add(name, FilterEqual, label...)
	field.setType(FilterFieldSelect)
	return fields.NewFilterSelect(field)
}

func (f *Filter) Switch(name string, label ...string) *fields.FilterSwitch {
	field := f.add(name, FilterEqual, label...)
	field.setType(FilterFieldSwitch)
	return fields.NewFilterSwitch(field)
}

func (f *Filter) Cascader(name string, label ...string) *fields.FilterCascader {
	field := f.add(name, FilterEqual, label...)
	field.setType(typeCascader)
	return fields.NewFilterCascader(field)
}

func (f *Filter) Radio(name string, label ...string) *fields.FilterSelect {
	field := f.add(name, FilterEqual, label...)
	field.setType(typeRadio)
	return fields.NewFilterSelect(field)
}

func (f *Filter) Checkbox(name string, label ...string) *fields.FilterSelect {
	field := f.add(name, FilterIn, label...)
	field.setType(typeCheckbox)
	return fields.NewFilterSelect(field)
}

func (f *Filter) Date(name string, label ...string) *fields.FilterDate {
	field := f.add(name, FilterEqual, label...)
	field.setType(FilterFieldDate)
	return fields.NewFilterDate(field)
}

func (f *Filter) DateRange(name string, label ...string) *fields.FilterDateRange {
	field := f.add(name, FilterBetween, label...)
	field.setType(FilterFieldDateRange)
	field.setDefaultRangeParams()
	return fields.NewFilterDateRange(field)
}

func (f *Filter) Datetime(name string, label ...string) *fields.FilterDate {
	field := f.add(name, FilterEqual, label...)
	field.setType(typeDatetime)
	return fields.NewFilterDate(field)
}

func (f *Filter) DatetimeRange(name string, label ...string) *fields.FilterDateRange {
	field := f.add(name, FilterBetween, label...)
	field.setType(typeDatetimeRange)
	field.setDefaultRangeParams()
	return fields.NewFilterDateRange(field)
}

func (f *Filter) Time(name string, label ...string) *fields.FilterDate {
	field := f.add(name, FilterEqual, label...)
	field.setType(FilterFieldTime)
	return fields.NewFilterDate(field)
}

func (f *Filter) TimeRange(name string, label ...string) *fields.FilterDateRange {
	field := f.add(name, FilterBetween, label...)
	field.setType(FilterFieldTimeRange)
	field.setDefaultRangeParams()
	return fields.NewFilterDateRange(field)
}

func (f *Filter) Custom(name string, label ...string) *FilterField {
	return f.add(name, FilterCustom, label...)
}

func (f *Filter) add(name, operator string, label ...string) *FilterField {
	field := &FilterField{
		Field:    newField(name, label...),
		Operator: operator,
	}
	f.Fields = append(f.Fields, field)
	return field
}

type FilterField struct {
	Field
	Operator    string
	ApplyFn     FilterApplyFunc
	Default     any
	Placeholder string
}

func (f *FilterField) SetFilterAccess(access FieldAccess) { f.Field.setViewAccess(access) }

// FilterAccess 配置自定义筛选项的使用权限。
func (f *FilterField) FilterAccess(access FieldAccess) *FilterField {
	f.SetFilterAccess(access)
	return f
}

func (f *FilterField) SetDefault(value any)        { f.Default = value }
func (f *FilterField) SetPlaceholder(value string) { f.Placeholder = value }
func (f *FilterField) SetHelp(value string)        { f.Help = value }

func (f *FilterField) SetType(fieldType string) {
	f.setType(fieldType)
}

func (f *FilterField) SetColumn(column string) {
	f.Column = column
}

func (f *FilterField) SetOperator(operator string) {
	f.Operator = operator
	if operator == FilterBetween {
		f.setDefaultRangeParams()
		switch f.Type {
		case typeNumber:
			f.setType(FilterFieldNumberRange)
		case typeDate:
			f.setType(typeDateRange)
		case typeDatetime:
			f.setType(typeDatetimeRange)
		case typeTime:
			f.setType(typeTimeRange)
		}
	} else {
		switch f.Type {
		case FilterFieldNumberRange:
			f.setType(typeNumber)
		case typeDateRange:
			f.setType(typeDate)
		case typeDatetimeRange:
			f.setType(typeDatetime)
		case typeTimeRange:
			f.setType(typeTime)
		}
		delete(f.Props, "rangeParams")
	}
}

func (f *FilterField) SetProp(key string, value any) {
	f.setProp(key, value)
}

func (f *FilterField) SetOptions(options any) {
	if f.Type != FilterFieldMultipleSelect && f.Type != typeRadio && f.Type != typeCheckbox && f.Type != typeCascader {
		f.setType(FilterFieldSelect)
	}
	f.setSelectOptions(options)
}

func (f *FilterField) SetSource(table, valueField, labelField string) {
	if f.Type != FilterFieldMultipleSelect && f.Type != typeRadio && f.Type != typeCheckbox && f.Type != typeCascader {
		f.setType(FilterFieldSelect)
	}
	f.setSource(table, valueField, labelField)
}

func (f *FilterField) SetDependency(parentField string, foreignKey ...string) {
	f.setDependency(parentField, foreignKey...)
}

func (f *FilterField) SetSourceOrder(field, direction string) {
	f.setSourceOrder(field, direction)
}

func (f *FilterField) SetSearchable() {
	f.setSearchable()
}

func (f *FilterField) SetRemote() {
	f.setRemote()
}

func (f *FilterField) SetClearable(enabled ...bool) {
	f.setClearable(enabled...)
}

func (f *FilterField) SetLimit(limit int) {
	f.setLimit(limit)
}

func (f *FilterField) SetDefaultRangeParams() {
	f.setDefaultRangeParams()
}

func (f *FilterField) SetRangeParams(startParam, endParam string) {
	requireFieldNames(startParam, endParam)
	f.setProp("rangeParams", map[string]any{
		"start": startParam,
		"end":   endParam,
	})
}

func (f *FilterField) setDefaultRangeParams() {
	if _, ok := f.Props["rangeParams"]; ok {
		return
	}
	f.setProp("rangeParams", defaultRangeParams(f.Name))
}

func defaultRangeParams(fieldName string) map[string]any {
	return map[string]any{
		"start": fieldName + "_start",
		"end":   fieldName + "_end",
	}
}

// DefaultRangeParams 返回范围控件默认的起止查询参数名。
func DefaultRangeParams(fieldName string) map[string]any {
	return defaultRangeParams(fieldName)
}

func (f *FilterField) Apply(handler FilterApplyFunc) *FilterField {
	f.ApplyFn = handler
	return f
}

// FilterApplyFunc transforms the actual list/export model. Return the modified
// model so filters also work with immutable (Safe) models.
type FilterApplyFunc func(ctx context.Context, model *gdb.Model, value any) (*gdb.Model, error)
