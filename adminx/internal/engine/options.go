package engine

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// GetOptions 查询配置型列表、筛选或表单字段的动态选项。
func GetOptions(ctx context.Context, page pageconfig.Page, fieldName string, params map[string]any) (*OptionsOutput, error) {
	return query.GetOptions(ctx, page, fieldName, params)
}
