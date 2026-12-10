// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRoleMenu is the golang structure for table sys_role_menu.
type SysRoleMenu struct {
	Id        int         `json:"id"        orm:"id"         ` //
	RoleId    int         `json:"roleId"    orm:"role_id"    ` // Role ID
	MenuId    int         `json:"menuId"    orm:"menu_id"    ` // Menu ID
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` // 删除时间
}
