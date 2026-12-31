package pageconfig

import (
	"context"
	"strconv"
	"strings"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
)

type Form struct {
	Fields        []*FormField
	Tips          []*FormTip
	LayoutValue   *FormLayout
	ToolsValue    *FormTools
	FooterValue   *FormFooter
	ViewValue     *ExternalView
	Validators    []FormValidatorFunc
	IgnoredFields []string
	ConfirmText   string
}

func NewForm() *Form {
	return &Form{
		ToolsValue:  &FormTools{},
		FooterValue: &FormFooter{},
	}
}

func (f *Form) Text(name string, label ...string) *fields.FormText {
	return fields.NewFormText(f.add(name, FormFieldText, label...))
}

func (f *Form) Password(name string, label ...string) *fields.FormText {
	return fields.NewFormText(f.add(name, FormFieldPassword, label...))
}

func (f *Form) Email(name string, label ...string) *fields.FormText {
	return fields.NewFormText(f.add(name, FormFieldEmail, label...))
}

func (f *Form) Textarea(name string, label ...string) *fields.FormTextarea {
	return fields.NewFormTextarea(f.add(name, FormFieldTextarea, label...))
}

func (f *Form) Number(name string, label ...string) *fields.FormNumber {
	return fields.NewFormNumber(f.add(name, FormFieldNumber, label...))
}

func (f *Form) Select(name string, label ...string) *fields.FormSelect {
	return fields.NewFormSelect(f.add(name, FormFieldSelect, label...))
}

func (f *Form) Cascader(name string, label ...string) *fields.FormCascader {
	return fields.NewFormCascader(f.add(name, FormFieldCascader, label...))
}

func (f *Form) Transfer(name string, label ...string) *fields.FormTransfer {
	return fields.NewFormTransfer(f.add(name, FormFieldTransfer, label...))
}

func (f *Form) Area(provinceField, cityField, districtField string, label ...string) *fields.FormArea {
	requireFieldNames(provinceField, cityField, districtField)
	field := f.add(provinceField, FormFieldCascader, label...)
	field.SetProp("targetFields", []string{provinceField, cityField, districtField})
	field.SetProp("area", true)
	return fields.NewFormArea(field)
}

func (f *Form) Tag(name string, label ...string) *fields.FormTag {
	return fields.NewFormTag(f.add(name, FormFieldTag, label...))
}

func (f *Form) Radio(name string, label ...string) *fields.FormOptions {
	return fields.NewFormOptions(f.add(name, FormFieldRadio, label...))
}

func (f *Form) Checkbox(name string, label ...string) *fields.FormOptions {
	return fields.NewFormOptions(f.add(name, FormFieldCheckbox, label...))
}

func (f *Form) Switch(name string, label ...string) *fields.FormSwitch {
	field := f.add(name, FormFieldSwitch, label...)
	field.SetProp("activeValue", 1)
	field.SetProp("inactiveValue", 0)
	return fields.NewFormSwitch(field)
}

func (f *Form) Date(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldDate, label...))
}

func (f *Form) Datetime(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldDatetime, label...))
}

func (f *Form) DateRange(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldDateRange, label...))
}

func (f *Form) DateTimeRange(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldDatetimeRange, label...))
}

func (f *Form) Time(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldTime, label...))
}

func (f *Form) TimeRange(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldTimeRange, label...))
}

func (f *Form) Month(name string, label ...string) *fields.FormDate {
	return fields.NewFormDate(f.add(name, FormFieldDateMonth, label...))
}

func (f *Form) Image(name string, label ...string) *fields.FormImage {
	return fields.NewFormImage(f.add(name, FormFieldImage, label...))
}

func (f *Form) Images(name string, label ...string) *fields.FormImages {
	field := f.add(name, FormFieldImages, label...)
	field.SetProp("multiple", true)
	return fields.NewFormImages(field)
}

func (f *Form) File(name string, label ...string) *fields.FormFile {
	return fields.NewFormFile(f.add(name, FormFieldFile, label...))
}

func (f *Form) Files(name string, label ...string) *fields.FormFiles {
	field := f.add(name, FormFieldFiles, label...)
	field.SetProp("multiple", true)
	return fields.NewFormFiles(field)
}

func (f *Form) Divider(title ...string) *fields.FormGeneric {
	field := &FormField{Field: newDividerField(len(f.Fields)+1, title...)}
	f.Fields = append(f.Fields, field)
	return fields.NewFormGeneric(field)
}

func (f *Form) Hidden(name string, label ...string) *fields.FormGeneric {
	return fields.NewFormGeneric(f.add(name, FormFieldHidden, label...))
}

func (f *Form) Display(name string, label ...string) *fields.FormGeneric {
	return fields.NewFormGeneric(f.add(name, FormFieldDisplay, label...))
}

func (f *Form) KeyValue(name string, label ...string) *fields.FormKeyValue {
	return fields.NewFormKeyValue(f.add(name, FormFieldKeyValue, label...))
}

func (f *Form) Embeds(name string, label ...string) *fields.FormEmbeds {
	field := f.add(name, FormFieldEmbeds, label...)
	field.SetProp("fields", []map[string]any{})
	return fields.NewFormEmbeds(field)
}

func (f *Form) List(name string, label ...string) *fields.FormList {
	return fields.NewFormList(f.add(name, FormFieldList, label...))
}

func (f *Form) Table(name string, label ...string) *fields.FormTable {
	field := f.add(name, FormFieldTable, label...)
	field.SetProp("columns", []map[string]any{})
	return fields.NewFormTable(field)
}

func (f *Form) HasMany(name string, label ...string) *fields.FormHasMany {
	field := f.add(name, FormFieldHasMany, label...)
	field.SetProp("fields", []map[string]any{})
	return fields.NewFormHasMany(field)
}

func (f *Form) HasOne(name string, label ...string) *fields.FormHasOne {
	field := f.add(name, FormFieldHasOne, label...)
	field.SetProp("fields", []map[string]any{})
	return fields.NewFormHasOne(field)
}

func (f *Form) Ignore(fields ...string) *Form {
	requireFieldNames(fields...)
	f.IgnoredFields = append(f.IgnoredFields, fields...)
	return f
}

func (f *Form) Confirm(text string) *Form {
	f.ConfirmText = text
	return f
}

func (f *Form) Validator(handler FormValidatorFunc) *Form {
	if handler != nil {
		f.Validators = append(f.Validators, handler)
	}
	return f
}

func (f *Form) External(path string) *ExternalView {
	f.ViewValue = NewExternalView(path)
	return f.ViewValue
}

func (f *Form) Iframe(path string) *ExternalView {
	return f.External(path).WithTarget(LinkTargetIframe)
}

func (f *Form) Layout() *FormLayout {
	if f.LayoutValue == nil {
		f.LayoutValue = &FormLayout{Type: FormLayoutDefault}
	}
	return f.LayoutValue
}

func (f *Form) Columns(columns int) *Form {
	f.Layout().Columns(columns)
	return f
}

func (f *Form) Column(width any, items ...any) *Form {
	f.Layout().Column(width, f.collectColumnFields(items...)...)
	return f
}

func (f *Form) Tabs() *FormLayout {
	layout := f.Layout()
	layout.Type = FormLayoutTabs
	return layout
}

func (f *Form) Steps() *FormLayout {
	layout := f.Layout()
	layout.Type = FormLayoutSteps
	return layout
}

func (f *Form) Tab(key, title string, fields ...string) *Form {
	f.Tabs().Group(key, title, fields...)
	return f
}

func (f *Form) Step(key, title string, fields ...string) *Form {
	f.Steps().Group(key, title, fields...)
	return f
}

func (f *Form) VisibleWhen(field, operator string, value any, names ...string) *Form {
	requireFieldNames(field)
	requireFieldNames(names...)
	for _, name := range names {
		if formField := f.findField(name); formField != nil {
			formField.AddVisibleWhen(field, operator, value)
		}
	}
	return f
}

func (f *Form) Tools() *FormTools {
	return f.ToolsValue
}

func (f *Form) Footer() *FormFooter {
	return f.FooterValue
}

func (f *Form) add(name, fieldType string, label ...string) *FormField {
	field := &FormField{Field: newField(name, label...)}
	field.setType(fieldType)
	f.Fields = append(f.Fields, field)
	return field
}

func (f *Form) findField(name string) *FormField {
	for _, field := range f.Fields {
		if field.Name == name {
			return field
		}
	}
	return nil
}

func (f *Form) collectColumnFields(items ...any) []string {
	result := []string{}
	for _, item := range items {
		switch value := item.(type) {
		case string:
			result = append(result, value)
		case []string:
			result = append(result, value...)
		case func(*Form):
			start := len(f.Fields)
			value(f)
			for _, field := range f.Fields[start:] {
				result = append(result, field.Name)
			}
		}
	}
	return result
}

const (
	FormLayoutDefault = "default"
	FormLayoutTabs    = "tabs"
	FormLayoutSteps   = "steps"
)

type FormLayout struct {
	Type         string
	ColumnsValue int
	Groups       []FormGroup
	ColumnGroups []FormColumn
}

func (l *FormLayout) Columns(columns int) *FormLayout {
	if columns > 0 {
		l.ColumnsValue = columns
	}
	return l
}

func (l *FormLayout) Group(key, title string, fields ...string) *FormLayout {
	requireFieldNames(fields...)
	l.Groups = append(l.Groups, FormGroup{
		Key:    key,
		Title:  title,
		Fields: fields,
	})
	return l
}

func (l *FormLayout) Column(width any, fields ...string) *FormLayout {
	requireFieldNames(fields...)
	span := normalizeFormColumnSpan(width)
	if span <= 0 {
		return l
	}
	l.ColumnGroups = append(l.ColumnGroups, FormColumn{
		Span:   span,
		Fields: fields,
	})
	return l
}

func (l *FormLayout) Tab(key, title string, fields ...string) *FormLayout {
	l.Type = FormLayoutTabs
	return l.Group(key, title, fields...)
}

func (l *FormLayout) Step(key, title string, fields ...string) *FormLayout {
	l.Type = FormLayoutSteps
	return l.Group(key, title, fields...)
}

type FormGroup struct {
	Key         string
	Title       string
	Description string
	Fields      []string
}

type FormColumn struct {
	Span   int
	Fields []string
}

func (l *FormLayout) Description(key, description string) *FormLayout {
	for i := range l.Groups {
		if l.Groups[i].Key == key {
			l.Groups[i].Description = description
			break
		}
	}
	return l
}

func normalizeFormColumnSpan(width any) int {
	switch value := width.(type) {
	case int:
		return clampFormColumnSpan(value)
	case int64:
		return clampFormColumnSpan(int(value))
	case float64:
		if value > 0 && value <= 1 {
			return clampFormColumnSpan(int(value * 24))
		}
		return clampFormColumnSpan(int(value))
	case string:
		return normalizeFormColumnSpanString(value)
	default:
		return 0
	}
}

func normalizeFormColumnSpanString(value string) int {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if strings.Contains(value, "/") {
		parts := strings.SplitN(value, "/", 2)
		numerator, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		denominator, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil || denominator <= 0 {
			return 0
		}
		return clampFormColumnSpan(int((numerator / denominator) * 24))
	}
	if strings.HasSuffix(value, "%") {
		percent, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
		if err != nil {
			return 0
		}
		return clampFormColumnSpan(int((percent / 100) * 24))
	}
	span, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return clampFormColumnSpan(span)
}

func clampFormColumnSpan(span int) int {
	if span < 1 {
		return 1
	}
	if span > 24 {
		return 24
	}
	return span
}

type FormField struct {
	Field
	Rules                 []Rule
	Default               any
	Placeholder           string
	VisibleWhen           []Condition
	DisabledWhen          []Condition
	Readonly              bool
	Disabled              bool
	Required              bool
	UniqueNameValue       bool
	UniqueValueValue      bool
	UniqueValueMessage    string
	OptimisticLockValue   bool
	OptimisticLockMessage string
	RemovableValue        bool
	DisplayFormatter      func(value any) string
}

func (f *FormField) SetViewAccess(access FieldAccess) { f.Field.setViewAccess(access) }

func (f *FormField) SetWriteAccess(access FieldAccess) { f.WriteAccessRule = &access }

func (f *FormField) SetType(fieldType string) {
	f.setType(fieldType)
}

func (f *FormField) SetProp(key string, value any) {
	f.setProp(key, value)
}

func (f *FormField) SetOptions(options any) {
	f.setSelectOptions(options)
}

func (f *FormField) SetSource(table, valueField, labelField string) {
	f.setSource(table, valueField, labelField)
}

func (f *FormField) SetDependency(parentField string, foreignKey ...string) {
	f.setDependency(parentField, foreignKey...)
}

func (f *FormField) SetSourceOrder(field, direction string) {
	f.setSourceOrder(field, direction)
}

func (f *FormField) SetSearchable() {
	f.setSearchable()
}

func (f *FormField) SetRemote() {
	f.setRemote()
}

func (f *FormField) SetClearable(enabled ...bool) {
	f.setClearable(enabled...)
}

func (f *FormField) SetLimit(limit int) {
	f.setLimit(limit)
}

func (f *FormField) SetCropperEnabled(enabled ...bool) {
	value := true
	if len(enabled) > 0 {
		value = enabled[0]
	}
	f.setCropperProp("enabled", value)
}

func (f *FormField) SetCropperAspectRatio(value float64) {
	f.setCropperProp("aspectRatio", value)
}

func (f *FormField) SetCropperViewMode(value int) {
	f.setCropperProp("viewMode", value)
}

func (f *FormField) SetCropperOutput(width, height int) {
	if width > 0 {
		f.setCropperProp("outputWidth", width)
	}
	if height > 0 {
		f.setCropperProp("outputHeight", height)
	}
}

func (f *FormField) SetCropperProp(key string, value any) {
	f.setCropperProp(key, value)
}

func (f *FormField) SetDefault(value any) {
	f.Default = value
}

func (f *FormField) SetDisplayFormatter(formatter func(value any) string) {
	f.DisplayFormatter = formatter
}

func (f *FormField) SetRequired() {
	f.Required = true
}

func (f *FormField) SetHelp(text string) {
	f.Field.Help = text
}

func (f *FormField) SetPlaceholder(text string) {
	f.Placeholder = text
}

func (f *FormField) SetReadonly() {
	f.Readonly = true
}

func (f *FormField) SetDisabled() {
	f.Disabled = true
}

func (f *FormField) AddRule(name string, value any, message string) {
	f.Rules = append(f.Rules, Rule{Name: name, Value: value, Message: message})
}

func (f *FormField) SetRegex(pattern, message string) {
	if pattern == "" {
		return
	}
	f.AddRule("regex", pattern, message)
}

func (f *FormField) SetUniqueName() {
	f.UniqueNameValue = true
}

func (f *FormField) SetUniqueValue(message ...string) {
	f.UniqueValueValue = true
	if len(message) > 0 {
		f.UniqueValueMessage = message[0]
	}
}

func (f *FormField) SetOptimisticLock(message ...string) {
	f.OptimisticLockValue = true
	if len(message) > 0 {
		f.OptimisticLockMessage = message[0]
	}
}

func (f *FormField) SetRemovable() {
	f.RemovableValue = true
}

func (f *FormField) AddVisibleWhen(field, operator string, value any) {
	requireFieldNames(field)
	f.VisibleWhen = append(f.VisibleWhen, Condition{Field: field, Operator: operator, Value: value})
}

type FormTools struct {
	ListDisabled   bool
	DeleteDisabled bool
	ViewDisabled   bool
}

func (t *FormTools) DisableList() *FormTools {
	t.ListDisabled = true
	return t
}

func (t *FormTools) DisabledeleteRecord() *FormTools {
	t.DeleteDisabled = true
	return t
}

func (t *FormTools) DisableView() *FormTools {
	t.ViewDisabled = true
	return t
}

type FormFooter struct {
	ResetDisabled  bool
	SubmitDisabled bool
}

type FormValidatorFunc func(ctx context.Context, data FormData) error

func (f *FormFooter) DisableReset() *FormFooter {
	f.ResetDisabled = true
	return f
}

func (f *FormFooter) DisableSubmit() *FormFooter {
	f.SubmitDisabled = true
	return f
}
