// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure of table sys_menu for DAO operations like Where/Data.
type SysMenu struct {
	g.Meta    `orm:"table:sys_menu, do:true"`
	Id        interface{} //
	ParentId  interface{} // Parent Menu ID
	Name      interface{} // Menu Name
	Path      interface{} // Route Path
	Component interface{} // Component Path
	Perms     interface{} // Permission Identifier
	Icon      interface{} // Icon
	Type      interface{} // Type: 1:Menu, 2:Button
	OrderNum  interface{} // Sort Order
	Status    interface{} // Status: 1:Enabled, 0:Disabled
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time // 删除时间
}
