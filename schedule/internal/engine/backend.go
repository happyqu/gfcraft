package engine

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	appconfig "github.com/happyqu/gfcraft/config"
)

// backgroundModel 仅为当前查询创建降噪 ORM 对象。
// GoFrame DB.Ctx 克隆 Core，复用连接池；只修改副本的 Logger，不修改共享 DB。
// 不缓存带上下文的 DB，也不关闭共享连接池。
func backgroundModel(ctx context.Context, db gdb.DB, table string) *gdb.Model {
	if ctx == nil {
		ctx = context.Background()
	}
	queryDB := db.Ctx(ctx)
	queryDB.GetCore().SetLogger(appconfig.BackgroundSQLLogger())
	return queryDB.Model(table).Safe()
}
