package fields

import (
	"strings"

	"github.com/happyqu/gfcraft/utils/dateutil"
)

// SubmitOnChange 让行操作表单仅在日期改变时提交该字段。
func (f *FormDate) SubmitOnChange() *FormDate {
	f.field.SetProp("submitOnChange", true)
	return f
}

func (f *FormDate) Required() *FormDate         { f.field.SetRequired(); return f }
func (f *FormDate) Default(value any) *FormDate { f.field.SetDefault(value); return f }

// Format 设置日期或时间格式，支持 PHP 风格格式符、dateutil 常量和 HH:mm 等前端格式。
// 会自动转换为前端选择器的 value-format。
func (f *FormDate) Format(format string) *FormDate {
	f.field.SetProp("valueFormat", phpToElementFormat(format))
	return f
}

// DateRangeFields 设置日期或时间范围映射到哪两个数据库字段。
func (f *FormDate) DateRangeFields(startField, endField string) *FormDate {
	RequireFieldName(startField, endField)
	f.field.SetProp("rangeFields", []string{startField, endField})
	return f
}

func (f *FormDate) Help(text string) *FormDate        { f.field.SetHelp(text); return f }
func (f *FormDate) Placeholder(text string) *FormDate { f.field.SetPlaceholder(text); return f }
func (f *FormDate) Disabled() *FormDate               { f.field.SetDisabled(); return f }
func (f *FormDate) Regex(pattern, message string) *FormDate {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormDate) UniqueValue(message ...string) *FormDate {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormDate) OptimisticLock(message ...string) *FormDate {
	f.field.SetOptimisticLock(message...)
	return f
}
func (f *FormDate) VisibleWhen(field, operator string, value any) *FormDate {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

// SubmitOnChange 让行操作表单仅在开关改变时提交该字段。
func (f *FormSwitch) SubmitOnChange() *FormSwitch {
	f.field.SetProp("submitOnChange", true)
	return f
}

func (f *FormSwitch) Required() *FormSwitch         { f.field.SetRequired(); return f }
func (f *FormSwitch) Default(value any) *FormSwitch { f.field.SetDefault(value); return f }
func (f *FormSwitch) Help(text string) *FormSwitch  { f.field.SetHelp(text); return f }
func (f *FormSwitch) Disabled() *FormSwitch         { f.field.SetDisabled(); return f }
func (f *FormSwitch) Regex(pattern, message string) *FormSwitch {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormSwitch) UniqueValue(message ...string) *FormSwitch {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormSwitch) ActiveValue(value any) *FormSwitch {
	f.field.SetProp("activeValue", value)
	return f
}
func (f *FormSwitch) InactiveValue(value any) *FormSwitch {
	f.field.SetProp("inactiveValue", value)
	return f
}
func (f *FormSwitch) ActiveText(text string) *FormSwitch {
	f.field.SetProp("activeText", text)
	return f
}
func (f *FormSwitch) InactiveText(text string) *FormSwitch {
	f.field.SetProp("inactiveText", text)
	return f
}
func (f *FormSwitch) VisibleWhen(field, operator string, value any) *FormSwitch {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormGeneric) Required() *FormGeneric         { f.field.SetRequired(); return f }
func (f *FormGeneric) Default(value any) *FormGeneric { f.field.SetDefault(value); return f }
func (f *FormGeneric) Help(text string) *FormGeneric  { f.field.SetHelp(text); return f }
func (f *FormGeneric) Placeholder(text string) *FormGeneric {
	f.field.SetPlaceholder(text)
	return f
}
func (f *FormGeneric) Readonly() *FormGeneric { f.field.SetReadonly(); return f }
func (f *FormGeneric) Disabled() *FormGeneric { f.field.SetDisabled(); return f }
func (f *FormGeneric) Regex(pattern, message string) *FormGeneric {
	f.field.SetRegex(pattern, message)
	return f
}
func (f *FormGeneric) Content(value any) *FormGeneric {
	f.field.SetProp("content", value)
	return f
}
func (f *FormGeneric) Html(content string) *FormGeneric {
	f.field.SetProp("content", content)
	f.field.SetProp("html", true)
	return f
}
func (f *FormGeneric) HTML(content string) *FormGeneric {
	return f.Html(content)
}
func (f *FormGeneric) With(formatter func(value any) string) *FormGeneric {
	f.field.SetDisplayFormatter(formatter)
	f.field.SetProp("html", true)
	return f
}
func (f *FormGeneric) UniqueValue(message ...string) *FormGeneric {
	f.field.SetUniqueValue(message...)
	return f
}
func (f *FormGeneric) OptimisticLock(message ...string) *FormGeneric {
	f.field.SetOptimisticLock(message...)
	return f
}
func (f *FormGeneric) VisibleWhen(field, operator string, value any) *FormGeneric {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

// phpToElementFormat 将 PHP 风格日期格式（如 Y-m-d H:i:s）转为 el-date-picker 格式（YYYY-MM-DD HH:mm:ss）。
func phpToElementFormat(format string) string {
	// 先通过 dateutil.GoLayout 验证格式，已是 Go layout 或 PHP 格式均可
	goLayout := dateutil.GoLayout(format)

	// 保留 Element Plus 的日期和时刻格式符。
	if strings.Contains(format, "YYYY") || strings.Contains(format, "DD") ||
		strings.Contains(format, "HH") || strings.Contains(format, "hh") {
		return format
	}

	tokens := []struct {
		php string
		ep  string
	}{
		{"Y", "YYYY"}, {"y", "YY"},
		{"m", "MM"}, {"n", "M"},
		{"d", "DD"}, {"j", "D"},
		{"H", "HH"}, {"h", "hh"}, {"g", "h"},
		{"i", "mm"}, {"s", "ss"},
		{"A", "A"}, {"a", "a"},
	}

	var builder strings.Builder
	escaped := false
	for _, r := range format {
		char := string(r)
		if escaped {
			builder.WriteString(char)
			escaped = false
			continue
		}
		if char == "\\" {
			escaped = true
			continue
		}
		replaced := false
		for _, token := range tokens {
			if char == token.php {
				builder.WriteString(token.ep)
				replaced = true
				break
			}
		}
		if !replaced {
			builder.WriteString(char)
		}
	}

	_ = goLayout // dateutil 已验证过
	return builder.String()
}
