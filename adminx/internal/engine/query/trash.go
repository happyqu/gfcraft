package query

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

func CheckTrashMode(ctx context.Context, page pageconfig.Page, mode string) error {
	switch mode {
	case "", "normal":
		return nil
	case "deleted", "all":
		if !access.CanViewTrash(ctx, page) {
			return exception.Error("无权查看已删除数据", 403)
		}
		return nil
	default:
		return exception.Error("删除状态无效")
	}
}

// NewListModel 仅对列表和导出放开主表软删除，保留页面数据范围。
func NewListModel(ctx context.Context, page pageconfig.Page, mode string) (*gdb.Model, error) {
	if err := CheckTrashMode(ctx, page, mode); err != nil {
		return nil, err
	}
	model, err := NewModel(ctx, page)
	if err != nil || mode == "" || mode == "normal" {
		return model, err
	}
	model = model.Unscoped()
	if mode == "deleted" {
		model = model.WhereNotNull(pageconfig.QueryMainColumnName(page, "deleted_at"))
	}
	// Unscoped 也会取消 Join 的软删除条件，恢复声明式关联表的限制。
	if q := pageconfig.ConfiguredQuery(page); q != nil {
		for _, join := range q.JoinValues {
			parts := strings.Fields(join.Table)
			if len(parts) == 0 || len(parts) > 3 || (len(parts) == 3 && !strings.EqualFold(parts[1], "as")) {
				return nil, exception.Error("删除状态查询需要明确的关联表名和别名")
			}
			fields, err := source.ReadDatabase(page).TableFields(ctx, parts[0])
			if err != nil {
				return nil, err
			}
			for _, name := range []string{"deleted_at", "delete_at"} {
				if fields[name] != nil {
					model = model.WhereNull(parts[len(parts)-1] + "." + name)
					break
				}
			}
		}
	}
	return model, nil
}
