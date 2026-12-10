// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysOperationLogDao is the data access object for table sys_operation_log.
type SysOperationLogDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns SysOperationLogColumns // columns contains all the column names of Table for convenient usage.
}

// SysOperationLogColumns defines and stores column names for table sys_operation_log.
type SysOperationLogColumns struct {
	Id           string // 主键ID
	UserId       string // 操作用户ID
	Username     string // 操作用户名
	Module       string // 操作模块
	Action       string // 操作类型：create/update/delete/export/login/logout/other
	ResourceType string // 资源类型：user/role/menu/lottery_activity/etc
	ResourceId   string // 资源ID
	Description  string // 操作描述
	RequestData  string // 请求数据
	ResponseData string // 响应数据
	IpAddress    string // IP地址
	UserAgent    string // 用户代理
	Status       string // 状态：1-成功，0-失败
	ErrorMsg     string // 错误信息
	Duration     string // 执行时长（毫秒）
	CreatedAt    string // 创建时间
}

// sysOperationLogColumns holds the columns for table sys_operation_log.
var sysOperationLogColumns = SysOperationLogColumns{
	Id:           "id",
	UserId:       "user_id",
	Username:     "username",
	Module:       "module",
	Action:       "action",
	ResourceType: "resource_type",
	ResourceId:   "resource_id",
	Description:  "description",
	RequestData:  "request_data",
	ResponseData: "response_data",
	IpAddress:    "ip_address",
	UserAgent:    "user_agent",
	Status:       "status",
	ErrorMsg:     "error_msg",
	Duration:     "duration",
	CreatedAt:    "created_at",
}

// NewSysOperationLogDao creates and returns a new DAO object for table data access.
func NewSysOperationLogDao() *SysOperationLogDao {
	return &SysOperationLogDao{
		group:   "default",
		table:   "sys_operation_log",
		columns: sysOperationLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SysOperationLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *SysOperationLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SysOperationLogDao) Columns() SysOperationLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SysOperationLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SysOperationLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SysOperationLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
