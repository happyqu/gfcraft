// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure for table sys_menu.
type SysMenu struct {
	Id        int         `json:"id"        orm:"id"         ` //
	ParentId  int         `json:"parentId"  orm:"parent_id"  ` // Parent Menu ID
	Name      string      `json:"name"      orm:"name"       ` // Menu Name
	Path      string      `json:"path"      orm:"path"       ` // Route Path
	Component string      `json:"component" orm:"component"  ` // Component Path
	Perms     string      `json:"perms"     orm:"perms"      ` // Permission Identifier
	Icon      string      `json:"icon"      orm:"icon"       ` // Icon
	Type      int         `json:"type"      orm:"type"       ` // Type: 1:Menu, 2:Button
	OrderNum  int         `json:"orderNum"  orm:"order_num"  ` // Sort Order
	Status    int         `json:"status"    orm:"status"     ` // Status: 1:Enabled, 0:Disabled
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" ` // 删除时间
}
