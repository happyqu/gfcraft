// Package source 负责 AdminX 的数据来源解析、查询模型和写模型构建。
//
// 本包只处理 DAO、数据库组、表名和数据范围，不包含列表筛选、表单校验或
// 关联保存等业务执行逻辑。
package source

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// DAOModel 是 AdminX 接受的 GoFrame DAO 查询能力。
type DAOModel interface {
	Ctx(ctx context.Context) *gdb.Model
}

// TableProvider 是 AdminX 接受的 DAO 表名能力。
type TableProvider interface {
	Table() string
}

type daoDatabase interface {
	DB() gdb.DB
}

type daoGroup interface {
	Group() string
}

// PageDAO 返回页面显式声明的 DAO。
func PageDAO(page any) any {
	if p, ok := page.(pageconfig.DaoPage); ok {
		return p.Dao()
	}
	return nil
}

// PageGroup 返回页面显式声明的数据库组。
func PageGroup(page any) string {
	if p, ok := page.(pageconfig.DatabasePage); ok {
		return p.DatabaseGroup()
	}
	return ""
}

// Database 按显式数据库组、DAO 数据库或默认数据库的顺序解析连接。
func Database(page any, value any, group string) gdb.DB {
	if group == "" {
		group = PageGroup(page)
	}
	if group != "" {
		return g.DB(group)
	}
	if dao, ok := value.(daoDatabase); ok {
		return dao.DB()
	}
	if dao, ok := value.(daoGroup); ok {
		return g.DB(dao.Group())
	}
	return g.DB()
}

// TrashDatabase 软删除元数据和事务必须使用 DAO 声明的连接。
// 仅有 Ctx 的 DAO 可能指向其他库，不能猜测其使用默认连接。
func TrashDatabase(page pageconfig.Page, src pageconfig.QuerySource) (gdb.DB, error) {
	_, hasDB := src.DAO.(daoDatabase)
	_, hasGroup := src.DAO.(daoGroup)
	if src.DAO != nil && src.Group == "" && PageGroup(page) == "" && !hasDB && !hasGroup {
		return nil, exception.Error("无法确认软删除数据源，请提供 DAO.DB()、DAO.Group() 或显式配置数据库组")
	}
	db := Database(page, src.DAO, src.Group)
	if db == nil {
		return nil, exception.Error("软删除数据源未返回数据库连接")
	}
	return db, nil
}

// Model 使用显式表名或 DAO 构建安全的查询模型。
func Model(ctx context.Context, page any, value any, table, group string) (*gdb.Model, error) {
	if table != "" {
		return Database(page, value, group).Model(table).Safe().Ctx(ctx), nil
	}
	dao, ok := value.(DAOModel)
	if !ok {
		return nil, exception.Error("数据来源DAO不支持查询模型")
	}
	model := dao.Ctx(ctx)
	if model == nil {
		return nil, exception.Error("数据来源DAO未返回查询模型")
	}
	if group == "" {
		group = PageGroup(page)
	}
	if group != "" {
		model = model.DB(g.DB(group)).Ctx(ctx)
	}
	return model, nil
}

// ApplyScope 将页面声明的数据范围应用到查询模型。
func ApplyScope(ctx context.Context, page any, scope pageconfig.ModelScope, model *gdb.Model) (*gdb.Model, error) {
	if model == nil {
		return nil, exception.Error("数据来源未返回查询模型")
	}
	if scoped, ok := page.(pageconfig.ScopePage); ok {
		var err error
		model, err = scoped.Scope(ctx, scope, model)
		if err != nil {
			return nil, err
		}
		if model == nil {
			return nil, exception.Error("数据范围回调未返回查询模型")
		}
	}
	return model, nil
}

// RequireWritableRecords 在 Hook 和子表写入前锁定并校验主表记录归属。
func RequireWritableRecords(ctx context.Context, tx gdb.TX, model *gdb.Model, ids []int) error {
	unique := map[int]bool{}
	for _, id := range ids {
		if id <= 0 {
			return exception.Error("缺少有效记录ID")
		}
		unique[id] = true
	}
	records, err := model.Clone().TX(tx).Fields("id").WherePri(ids).LockUpdate().All()
	if err != nil {
		return err
	}
	if len(records) != len(unique) {
		return exception.Error("记录不存在或无权操作")
	}
	return nil
}

// PageModel 始终基于写 DAO 构建主模型；页面 Query 只影响读取。
func PageModel(ctx context.Context, page pageconfig.Page) (*gdb.Model, error) {
	value := PageDAO(page)
	model, err := Model(ctx, page, value, "", "")
	if err != nil {
		return nil, err
	}
	table := page.Table()
	if dao, ok := value.(TableProvider); ok {
		table = dao.Table()
	}
	return ApplyScope(ctx, page, pageconfig.ModelScope{Table: table, Operation: pageconfig.ModelWrite}, model)
}

// ReadDatabase 返回页面读取查询使用的数据库连接。
func ReadDatabase(page any) gdb.DB {
	if p, ok := page.(pageconfig.Page); ok {
		resolved := pageconfig.ResolveQuerySource(p, pageconfig.ConfiguredQuery(p))
		return Database(page, resolved.DAO, resolved.Group)
	}
	return Database(page, PageDAO(page), "")
}

// RelationTableModel 为关联子表构建查询或写入模型，并应用数据范围。
func RelationTableModel(ctx context.Context, tx gdb.TX, page pageconfig.Page, table, operation string) (*gdb.Model, error) {
	var model *gdb.Model
	if tx != nil {
		model = tx.Model(table).Safe().Ctx(ctx)
	} else if operation == pageconfig.ModelRead {
		model = ReadDatabase(page).Model(table).Safe().Ctx(ctx)
	} else {
		model = Database(page, PageDAO(page), "").Model(table).Safe().Ctx(ctx)
	}
	return ApplyScope(ctx, page, pageconfig.ModelScope{Table: table, Operation: operation}, model)
}
