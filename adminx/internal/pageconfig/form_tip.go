package pageconfig

import "strings"

// FormTip 描述表单顶部的说明提示，支持按字段条件显隐和文本占位符。
type FormTip struct {
	TypeValue        string
	TitleValue       string
	ContentValue     string
	ClosableValue    bool
	ShowIconValue    bool
	VisibleWhenValue []Condition
}

func (f *Form) Tip(content string) *FormTip {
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

func (t *FormTip) VisibleWhen(field, operator string, value any) *FormTip {
	t.VisibleWhenValue = append(t.VisibleWhenValue, Condition{
		Field:    field,
		Operator: operator,
		Value:    value,
	})
	return t
}

func formTipEnabled(enabled []bool) bool {
	return len(enabled) == 0 || enabled[0]
}
