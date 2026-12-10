// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysOperationLog is the golang structure of table sys_operation_log for DAO operations like Where/Data.
type SysOperationLog struct {
	g.Meta       `orm:"table:sys_operation_log, do:true"`
	Id           interface{} // 主键ID
	UserId       interface{} // 操作用户ID
	Username     interface{} // 操作用户名
	Module       interface{} // 操作模块
	Action       interface{} // 操作类型：create/update/delete/export/login/logout/other
	ResourceType interface{} // 资源类型：user/role/menu/lottery_activity/etc
	ResourceId   interface{} // 资源ID
	Description  interface{} // 操作描述
	RequestData  interface{} // 请求数据
	ResponseData interface{} // 响应数据
	IpAddress    interface{} // IP地址
	UserAgent    interface{} // 用户代理
	Status       interface{} // 状态：1-成功，0-失败
	ErrorMsg     interface{} // 错误信息
	Duration     interface{} // 执行时长（毫秒）
	CreatedAt    *gtime.Time // 创建时间
}
