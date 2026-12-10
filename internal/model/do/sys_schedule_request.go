// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduleRequest is the golang structure of table sys_schedule_request for DAO operations like Where/Data.
type SysScheduleRequest struct {
	g.Meta      `orm:"table:sys_schedule_request, do:true"`
	Id          any         //
	TaskCode    any         //
	Status      any         //
	Message     any         //
	CreatedAt   *gtime.Time //
	StartedAt   *gtime.Time //
	FinishedAt  *gtime.Time //
	HeartbeatAt *gtime.Time //
}
