package pageconfig

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
)

// Page 描述一个配置型后台页面。
type Page interface {
	Key() string
	Title() string
	Permission() string
	Table() string
	Grid() *Grid
	Filter() *Filter
	Form() *Form
	Detail() *Detail
}

// QueryPage 用于覆盖默认查询，适合关联表或外部数据源。
type QueryPage interface {
	Query() *Query
}

// RelationsPage declares batched read-only belongs-to display relations.
type RelationsPage interface {
	Relations() *Relations
}

// DatabasePage selects the default group for table-based auxiliary models.
type DatabasePage interface {
	DatabaseGroup() string
}

const (
	ModelRead  = "read"
	ModelWrite = "write"
)

type ModelScope struct {
	Alias     string
	Table     string
	Operation string
}

// ScopePage applies table-specific data access rules to default CRUD, queries,
// relation models and options. Row/batch actions preflight the write scope;
// hooks and custom handlers still own authorization of their actual queries and writes.
type ScopePage interface {
	Scope(context.Context, ModelScope, *gdb.Model) (*gdb.Model, error)
}

// ExportPage 用于配置或替换默认导出行为。
type ExportPage interface {
	Export() *Export
}

// ActionPage 用于声明页面级操作。
type ActionPage interface {
	Actions() *Actions
}

// HookPage 用于自定义 CRUD 生命周期钩子。
type HookPage interface {
	Hooks() *Hooks
}

// DaoPage 提供默认 CRUD 使用的 DAO。
type DaoPage interface {
	Dao() any
}

type tableDao interface {
	Table() string
}

// BasePage 保存后台页面的公共元信息。
type BasePage struct {
	key           string
	title         string
	permission    string
	table         string
	dao           any
	databaseGroup string
}

// NewBasePage 使用稳定资源标识创建页面元信息。
func NewBasePage(key string) BasePage {
	return BasePage{
		key:        key,
		permission: key,
	}
}

func (p BasePage) Key() string {
	return p.key
}

func (p BasePage) Title() string {
	return p.title
}

func (p BasePage) Permission() string {
	return p.permission
}

func (p BasePage) Table() string {
	if p.table != "" {
		return p.table
	}
	if dao, ok := p.dao.(tableDao); ok {
		return dao.Table()
	}
	return ""
}

func (p BasePage) Dao() any {
	return p.dao
}

func (p BasePage) DatabaseGroup() string { return p.databaseGroup }

func (p BasePage) WithDatabaseGroup(group string) BasePage {
	p.databaseGroup = group
	return p
}

func (p BasePage) Detail() *Detail {
	return nil
}

func (p BasePage) Actions() *Actions {
	return NewActions()
}

func (p BasePage) WithTitle(title string) BasePage {
	p.title = title
	return p
}

func (p BasePage) WithPermission(permission string) BasePage {
	p.permission = permission
	return p
}

func (p BasePage) WithTable(table string) BasePage {
	p.table = table
	return p
}

func (p BasePage) WithDao(dao any) BasePage {
	p.dao = dao
	return p
}
