// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduleRequest is the golang structure for table sys_schedule_request.
type SysScheduleRequest struct {
	Id          uint64      `json:"id"          orm:"id"           ` //
	TaskCode    string      `json:"taskCode"    orm:"task_code"    ` //
	Status      string      `json:"status"      orm:"status"       ` //
	Message     string      `json:"message"     orm:"message"      ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	StartedAt   *gtime.Time `json:"startedAt"   orm:"started_at"   ` //
	FinishedAt  *gtime.Time `json:"finishedAt"  orm:"finished_at"  ` //
	HeartbeatAt *gtime.Time `json:"heartbeatAt" orm:"heartbeat_at" ` //
}
