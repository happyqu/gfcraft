package adminx

import "github.com/happyqu/gfcraft/adminx/internal/pageconfig"

// TipType 汇总表单顶部提示可用的样式。
var TipType = struct {
	Info    string
	Success string
	Warning string
	Error   string
}{
	Info:    pageconfig.TipTypeInfo,
	Success: pageconfig.TipTypeSuccess,
	Warning: pageconfig.TipTypeWarning,
	Error:   pageconfig.TipTypeError,
}
