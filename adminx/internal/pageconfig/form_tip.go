package pageconfig

import (
	"regexp"
	"strings"
)

var tipPlaceholder = regexp.MustCompile(`\{\{\s*([\w.-]+)\s*\}\}`)

func requireTipFields(template string) {
	for _, match := range tipPlaceholder.FindAllStringSubmatch(template, -1) {
		requireFieldNames(match[1])
	}
}

// FormTip 描述表单说明提示，支持字段定位、条件显隐和文本占位符。
type FormTip struct {
	TypeValue        string
	TitleValue       string
	ContentValue     string
	ClosableValue    bool
	ShowIconValue    bool
	PositionValue    string
	FieldValue       string
	VisibleWhenValue []Condition
}

func (f *Form) Tip(content string) *FormTip {
	requireTipFields(content)
	tip := &FormTip{
		TypeValue:    TypeInfo,
		ContentValue: content,
	}
	f.Tips = append(f.Tips, tip)
	return tip
}

func (t *FormTip) Type(value string) *FormTip {
	if value = strings.TrimSpace(value); value != "" {
		t.TypeValue = value
	}
	return t
}

func (t *FormTip) Title(value string) *FormTip {
	requireTipFields(value)
	t.TitleValue = value
	return t
}

func (t *FormTip) Closable(enabled ...bool) *FormTip {
	t.ClosableValue = formTipEnabled(enabled)
	return t
}

func (t *FormTip) ShowIcon(enabled ...bool) *FormTip {
	t.ShowIconValue = formTipEnabled(enabled)
	return t
}

// Before 将提示放在指定字段之前。
func (t *FormTip) Before(field string) *FormTip {
	requireFieldNames(strings.TrimSpace(field))
	t.PositionValue = "before"
	t.FieldValue = strings.TrimSpace(field)
	return t
}

// After 将提示放在指定字段之后。
func (t *FormTip) After(field string) *FormTip {
	requireFieldNames(strings.TrimSpace(field))
	t.PositionValue = "after"
	t.FieldValue = strings.TrimSpace(field)
	return t
}

func (t *FormTip) VisibleWhen(field, operator string, value any) *FormTip {
	requireFieldNames(strings.TrimSpace(field))
	t.VisibleWhenValue = append(t.VisibleWhenValue, Condition{
		Field:    strings.TrimSpace(field),
		Operator: strings.TrimSpace(operator),
		Value:    value,
	})
	return t
}

func formTipEnabled(enabled []bool) bool {
	return len(enabled) == 0 || enabled[0]
}
