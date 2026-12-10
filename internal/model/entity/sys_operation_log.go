// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysOperationLog is the golang structure for table sys_operation_log.
type SysOperationLog struct {
	Id           uint64      `json:"id"           orm:"id"            ` // 主键ID
	UserId       int         `json:"userId"       orm:"user_id"       ` // 操作用户ID
	Username     string      `json:"username"     orm:"username"      ` // 操作用户名
	Module       string      `json:"module"       orm:"module"        ` // 操作模块
	Action       string      `json:"action"       orm:"action"        ` // 操作类型：create/update/delete/export/login/logout/other
	ResourceType string      `json:"resourceType" orm:"resource_type" ` // 资源类型：user/role/menu/lottery_activity/etc
	ResourceId   string      `json:"resourceId"   orm:"resource_id"   ` // 资源ID
	Description  string      `json:"description"  orm:"description"   ` // 操作描述
	RequestData  string      `json:"requestData"  orm:"request_data"  ` // 请求数据
	ResponseData string      `json:"responseData" orm:"response_data" ` // 响应数据
	IpAddress    string      `json:"ipAddress"    orm:"ip_address"    ` // IP地址
	UserAgent    string      `json:"userAgent"    orm:"user_agent"    ` // 用户代理
	Status       int         `json:"status"       orm:"status"        ` // 状态：1-成功，0-失败
	ErrorMsg     string      `json:"errorMsg"     orm:"error_msg"     ` // 错误信息
	Duration     int         `json:"duration"     orm:"duration"      ` // 执行时长（毫秒）
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` // 创建时间
}
