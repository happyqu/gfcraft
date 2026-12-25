package adminx

import "github.com/happyqu/gfcraft/adminx/internal/pageconfig"

// TagType 汇总标签和状态点可用的颜色。
var TagType = struct {
	Default string
	Primary string
	Success string
	Warning string
	Danger  string
	Info    string
}{
	Default: pageconfig.TagTypeDefault,
	Primary: pageconfig.TagTypePrimary,
	Success: pageconfig.TagTypeSuccess,
	Warning: pageconfig.TagTypeWarning,
	Danger:  pageconfig.TagTypeDanger,
	Info:    pageconfig.TagTypeInfo,
}
