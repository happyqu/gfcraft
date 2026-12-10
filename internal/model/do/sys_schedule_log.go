// =================================================================================
// Code generated and maintained by GoFrame CLI tool style. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduleLog is the golang structure of table sys_schedule_log for DAO operations like Where/Data.
type SysScheduleLog struct {
	g.Meta      `orm:"table:sys_schedule_log, do:true"`
	Id          interface{} //
	TaskCode    interface{} //
	TaskName    interface{} //
	Status      interface{} //
	TriggerType interface{} //
	StartedAt   *gtime.Time //
	FinishedAt  *gtime.Time //
	DurationMs  interface{} //
	Message     interface{} //
	Error       interface{} //
	CreatedAt   *gtime.Time //
}
