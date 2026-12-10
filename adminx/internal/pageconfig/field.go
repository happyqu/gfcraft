package pageconfig

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	typeText           = "text"
	typePassword       = "password"
	typeEmail          = "email"
	typeURL            = "url"
	typeIP             = "ip"
	typeMobile         = "mobile"
	typeTextarea       = "textarea"
	typeNumber         = "number"
	typeMoney          = "money"
	typePercent        = "percent"
	typeSelect         = "select"
	typeMultipleSelect = "multi_select"
	typeTransfer       = "transfer"
	typeRemoteSelect   = "remote_select"
	typeTreeSelect     = "tree_select"
	typeCascader       = "cascader"
	typeRadio          = "radio"
	typeCheckbox       = "checkbox"
	typeTag            = "tag"
	typeLabel          = "label"
	typeLink           = "link"
	typeQRCode         = "qrcode"
	typeBool           = "bool"
	typeSwitch         = "switch"
	typeSlider         = "slider"
	typeRate           = "rate"
	typeColor          = "color"
	typeDate           = "date"
	typeDatetime       = "datetime"
	typeDateRange      = "date_range"
	typeDatetimeRange  = "datetime_range"
	typeDateMonth      = "month"
	typeTime           = "time"
	typeTimeRange      = "time_range"
	typeImage          = "image"
	typeImages         = "images"
	typeFile           = "file"
	typeFiles          = "files"
	typeHidden         = "hidden"
	typeDisplay        = "display"
	typeJSON           = "json"
	typeKeyValue       = "key_value"
	typeEmbeds         = "embeds"
	typeList           = "list"
	typeTable          = "table"
	typeHasMany        = "has_many"
	typeHasOne         = "has_one"
	typeCode           = "code"
	typeHTML           = "html"
	typeDivider        = "divider"
)

// FormField* 表示 Form 可以直接创建或编辑的字段类型。
const (
	FormFieldText           = typeText
	FormFieldPassword       = typePassword
	FormFieldEmail          = typeEmail
	FormFieldTextarea       = typeTextarea
	FormFieldNumber         = typeNumber
	FormFieldSelect         = typeSelect
	FormFieldMultipleSelect = typeMultipleSelect
	FormFieldTransfer       = typeTransfer
	FormFieldCascader       = typeCascader
	FormFieldTag            = typeTag
	FormFieldRadio          = typeRadio
	FormFieldCheckbox       = typeCheckbox
	FormFieldSwitch         = typeSwitch
	FormFieldDate           = typeDate
	FormFieldDatetime       = typeDatetime
	FormFieldDateRange      = typeDateRange
	FormFieldDatetimeRange  = typeDatetimeRange
	FormFieldDateMonth      = typeDateMonth
	FormFieldTime           = typeTime
	FormFieldTimeRange      = typeTimeRange
	FormFieldImage          = typeImage
	FormFieldImages         = typeImages
	FormFieldFile           = typeFile
	FormFieldFiles          = typeFiles
	FormFieldHidden         = typeHidden
	FormFieldDisplay        = typeDisplay
	FormFieldKeyValue       = typeKeyValue
	FormFieldEmbeds         = typeEmbeds
	FormFieldList           = typeList
	FormFieldTable          = typeTable
	FormFieldHasMany        = typeHasMany
	FormFieldHasOne         = typeHasOne
	FormFieldDivider        = typeDivider
)

// FilterField* 表示 Filter 支持的筛选控件类型。
const (
	FilterFieldText           = typeText
	FilterFieldNumber         = typeNumber
	FilterFieldNumberRange    = "number_range"
	FilterFieldSelect         = typeSelect
	FilterFieldMultipleSelect = typeMultipleSelect
	FilterFieldSwitch         = typeSwitch
	FilterFieldDate           = typeDate
	FilterFieldDateRange      = typeDateRange
	FilterFieldDatetime       = typeDatetime
	FilterFieldDatetimeRange  = typeDatetimeRange
	FilterFieldTime           = typeTime
	FilterFieldTimeRange      = typeTimeRange
	FilterFieldRadio          = typeRadio
	FilterFieldCheckbox       = typeCheckbox
	FilterFieldCascader       = typeCascader
)

// GridColumn* 表示 Grid 列可渲染或可编辑的展示类型。
const (
	GridColumnText     = typeText
	GridColumnPassword = typePassword
	GridColumnEmail    = typeEmail
	GridColumnURL      = typeURL
	GridColumnMobile   = typeMobile
	GridColumnTextarea = typeTextarea
	GridColumnNumber   = typeNumber
	GridColumnMoney    = typeMoney
	GridColumnPercent  = typePercent
	GridColumnSelect   = typeSelect
	GridColumnRadio    = typeRadio
	GridColumnCheckbox = typeCheckbox
	GridColumnTag      = typeTag
	GridColumnSwitch   = typeSwitch
	GridColumnDate     = typeDate
	GridColumnDatetime = typeDatetime
	GridColumnTime     = typeTime
	GridColumnImage    = typeImage
	GridColumnImages   = typeImages
	GridColumnFile     = typeFile
	GridColumnLink     = typeLink
	GridColumnQRCode   = typeQRCode
	GridColumnLabel    = typeLabel
	GridColumnBool     = typeBool
)

// DetailField* 表示详情页展示类型。
const (
	DetailFieldText    = typeText
	DetailFieldImage   = typeImage
	DetailFieldLink    = typeLink
	DetailFieldDivider = typeDivider
)

// Field 保存列表、搜索、表单和详情字段真正共用的元信息。
// Name 使用数据库列名，Schema 输出时转换为前端字段名。
type Field struct {
	ViewAccessRule     *FieldAccess
	WriteAccessRule    *FieldAccess
	InheritedViewRules []FieldViewRule
	Name               string
	Label              string
	Column             string
	Alias              string
	Type               string
	ValueType          string
	Options            Options
	Help               string
	Props              map[string]any
}

func newField(name string, label ...string) Field {
	field := Field{
		Name:  name,
		Label: name,
		Type:  typeText,
		Props: map[string]any{},
	}
	if len(label) > 0 && label[0] != "" {
		field.Label = label[0]
	}
	return field
}

func newDividerField(index int, title ...string) Field {
	field := newField("__divider_" + strconv.Itoa(index))
	field.Type = typeDivider
	field.Label = ""
	if len(title) > 0 {
		field.Label = title[0]
	}
	return field
}

func clientFieldName(column string) string {
	if !strings.Contains(column, "_") {
		return column
	}
	parts := strings.Split(column, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] == "" {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

func (f *Field) setType(fieldType string) {
	f.Type = fieldType
}

func (f *Field) setViewAccess(access FieldAccess) {
	f.ViewAccessRule = &access
	f.InheritedViewRules = nil
}

func (f *Field) setOptions(options Options) {
	f.Options = options
}

func (f *Field) setProp(key string, value any) {
	if f.Props == nil {
		f.Props = map[string]any{}
	}
	f.Props[key] = value
}

func (f *Field) setSelectOptions(options any) {
	switch value := options.(type) {
	case Options:
		f.setOptions(value)
	case []Option:
		f.setOptions(Options(value))
	case DependsOptions:
		f.setProp("dependsOptions", normalizeDependsOptions(value))
	case map[any]Options:
		f.setProp("dependsOptions", normalizeDependsOptions(DependsOptions(value)))
	case map[any][]Option:
		next := make(DependsOptions, len(value))
		for key, items := range value {
			next[key] = Options(items)
		}
		f.setProp("dependsOptions", normalizeDependsOptions(next))
	}
}

func (f *Field) setSource(table, valueField, labelField string) {
	f.setProp("source", map[string]any{
		"type":       "table",
		"table":      table,
		"valueField": valueField,
		"labelField": labelField,
	})
}

// SetSource 设置表字段选项来源。
func (f *Field) SetSource(table, valueField, labelField string) {
	f.setSource(table, valueField, labelField)
}

func (f *Field) setDependency(parentField string, foreignKey ...string) {
	dependency := map[string]any{
		"field": parentField,
	}
	if len(foreignKey) > 0 && foreignKey[0] != "" {
		dependency["foreignKey"] = foreignKey[0]
	}
	f.setProp("dependsOn", dependency)
}

func (f *Field) setSearchable() {
	f.setProp("searchable", true)
}

// SetSearchable 将字段选项标记为可搜索。
func (f *Field) SetSearchable() {
	f.setSearchable()
}

func (f *Field) setRemote() {
	f.setProp("remote", true)
	f.setSearchable()
}

func (f *Field) setClearable(enabled ...bool) {
	value := true
	if len(enabled) > 0 {
		value = enabled[0]
	}
	f.setProp("clearable", value)
}

func (f *Field) setLimit(limit int) {
	if limit > 0 {
		f.setProp("limit", limit)
	}
}

// SetLimit 设置字段选项查询上限。
func (f *Field) SetLimit(limit int) {
	f.setLimit(limit)
}

func (f *Field) setSourceOrder(field, direction string) {
	source, ok := f.Props["source"].(map[string]any)
	if !ok {
		source = map[string]any{}
	}
	source["orderBy"] = field
	source["orderDir"] = direction
	f.setProp("source", source)
}

func normalizeDependsOptions(options DependsOptions) map[string]Options {
	next := make(map[string]Options, len(options))
	for key, items := range options {
		next[fmt.Sprint(key)] = items
	}
	return next
}

func (f *Field) setCropperProp(key string, value any) {
	cropper, ok := f.Props["cropper"].(map[string]any)
	if !ok {
		cropper = map[string]any{}
	}
	cropper[key] = value
	f.setProp("cropper", cropper)
}

// Rule 描述一条校验规则。
type Rule struct {
	Name    string `json:"name"`
	Value   any    `json:"value,omitempty"`
	Message string `json:"message,omitempty"`
}

// Condition 描述声明式 UI 或操作条件。
type Condition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}
