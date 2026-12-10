package adminx

import "github.com/happyqu/gfcraft/adminx/internal/pageconfig"

// ActionType 汇总页面操作和全局操作可用的按钮样式。
var ActionType = struct {
	Default string
	Primary string
	Success string
	Warning string
	Danger  string
	Info    string
}{
	Default: pageconfig.ActionTypeDefault,
	Primary: pageconfig.ActionTypePrimary,
	Success: pageconfig.ActionTypeSuccess,
	Warning: pageconfig.ActionTypeWarning,
	Danger:  pageconfig.ActionTypeDanger,
	Info:    pageconfig.ActionTypeInfo,
}
