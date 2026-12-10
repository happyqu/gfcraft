// ==========================================================================
// 操作日志 DAO
// ==========================================================================

package dao

import (
	"github.com/happyqu/gfcraft/internal/dao/internal"
)

// sysOperationLogDao is the data access object for table sys_operation_log.
var sysOperationLogDao = internal.NewSysOperationLogDao()

// SysOperationLog returns the DAO for table sys_operation_log.
func SysOperationLog() *internal.SysOperationLogDao {
	return sysOperationLogDao
}
