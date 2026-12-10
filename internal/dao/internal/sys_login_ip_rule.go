// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysLoginIpRuleDao is the data access object for table sys_login_ip_rule.
type SysLoginIpRuleDao struct {
	table   string
	group   string
	columns SysLoginIpRuleColumns
}

// SysLoginIpRuleColumns defines and stores column names for table sys_login_ip_rule.
type SysLoginIpRuleColumns struct {
	Id          string
	RuleType    string
	IpRule      string
	Description string
	Status      string
	CreatedAt   string
	UpdatedAt   string
	DeletedAt   string
}

var sysLoginIpRuleColumns = SysLoginIpRuleColumns{
	Id:          "id",
	RuleType:    "rule_type",
	IpRule:      "ip_rule",
	Description: "description",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewSysLoginIpRuleDao creates and returns a new DAO object for table data access.
func NewSysLoginIpRuleDao() *SysLoginIpRuleDao {
	return &SysLoginIpRuleDao{
		group:   "default",
		table:   "sys_login_ip_rule",
		columns: sysLoginIpRuleColumns,
	}
}

func (dao *SysLoginIpRuleDao) DB() gdb.DB {
	return g.DB(dao.group)
}

func (dao *SysLoginIpRuleDao) Table() string {
	return dao.table
}

func (dao *SysLoginIpRuleDao) Columns() SysLoginIpRuleColumns {
	return dao.columns
}

func (dao *SysLoginIpRuleDao) Group() string {
	return dao.group
}

func (dao *SysLoginIpRuleDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

func (dao *SysLoginIpRuleDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
