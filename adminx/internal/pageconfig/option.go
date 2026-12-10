package pageconfig

import "fmt"

type Options []Option

type DependsOptions map[any]Options

// Option 是选择、单选、复选和枚举字段使用的标签值。
type Option struct {
	Label    string         `json:"label"`
	Value    any            `json:"value"`
	Disabled bool           `json:"disabled,omitempty"`
	Children Options        `json:"children,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`
}

// OptionMap 将值到标签的映射转换为选项列表。
func OptionMap(values map[any]string) Options {
	options := make([]Option, 0, len(values))
	for value, label := range values {
		options = append(options, Option{
			Label: label,
			Value: value,
		})
	}
	return options
}

// OptionItems 使用 value、label 交替参数创建选项列表。
func OptionItems(items ...any) Options {
	options := make([]Option, 0, len(items)/2)
	for i := 0; i+1 < len(items); i += 2 {
		options = append(options, Option{
			Value: items[i],
			Label: toString(items[i+1]),
		})
	}
	return options
}

func toString(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}
