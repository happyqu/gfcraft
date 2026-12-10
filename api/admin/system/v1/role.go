package v1

import "github.com/gogf/gf/v2/frame/g"

type RoleListReq struct {
	g.Meta   `path:"/admin/role/list" tags:"Admin" method:"get" summary:"获取角色列表"`
	Page     int     `json:"page" v:"required|min:1"`
	PageSize int     `json:"pageSize" v:"required|min:1|max:100"`
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	Status   *string `json:"status"`
}

type RoleListRes struct {
	List  interface{} `json:"list"`
	Total int         `json:"total"`
}

type RoleCreateReq struct {
	g.Meta  `path:"/admin/role/create" tags:"Admin" method:"post" summary:"创建角色"`
	Name    string `json:"name" v:"required|length:2,50"`
	Code    string `json:"code" v:"required|length:2,50"`
	Status  int    `json:"status" v:"in:0,1"`
	MenuIds []int  `json:"menuIds"`
}

type RoleCreateRes struct {
	Id int `json:"id"`
}

type RoleUpdateReq struct {
	g.Meta  `path:"/admin/role/update" tags:"Admin" method:"put" summary:"更新角色"`
	Id      int    `json:"id" v:"required|min:1"`
	Name    string `json:"name" v:"required|length:2,50"`
	Code    string `json:"code" v:"required|length:2,50"`
	Status  int    `json:"status" v:"in:0,1"`
	MenuIds []int  `json:"menuIds"`
}

type RoleUpdateRes struct{}

type RoleDeleteReq struct {
	g.Meta `path:"/admin/role/delete" tags:"Admin" method:"delete" summary:"删除角色"`
	Id     int `json:"id" v:"required|min:1"`
}

type RoleDeleteRes struct{}

type RoleDetailReq struct {
	g.Meta `path:"/admin/role/detail" tags:"Admin" method:"get" summary:"获取角色详情"`
	Id     int `json:"id" v:"required|min:1"`
}

type RoleDetailRes struct {
	Role    interface{} `json:"role"`
	MenuIds []int       `json:"menuIds"`
}

type RoleAssignPermissionsReq struct {
	g.Meta      `path:"/admin/role/assign-permissions" tags:"Admin" method:"put" summary:"为角色分配权限"`
	Id          int      `json:"id" v:"required|min:1"`
	Permissions []string `json:"permissions"`
	MenuIds     []int    `json:"menuIds"`
}

type RoleAssignPermissionsRes struct{}

type RolePermissionsReq struct {
	g.Meta `path:"/admin/role/permissions" tags:"Admin" method:"get" summary:"获取角色权限"`
	Id     int `json:"id" v:"required|min:1"`
}

type RolePermissionsRes struct {
	Permissions []string `json:"permissions"`
	MenuIds     []int    `json:"menuIds"`
}

type RoleCustomPermissionOptionsReq struct {
	g.Meta `path:"/admin/role/custom-permissions" tags:"Admin" method:"get" summary:"获取角色可选特殊权限"`
}

type RoleCustomPermissionOptionsRes struct {
	List interface{} `json:"list"`
}

// RoleChangeStatusReq 仅修改状态，不接收资料或角色关联。
type RoleChangeStatusReq struct {
	g.Meta `path:"/admin/role/status" tags:"Admin" method:"put" summary:"修改角色状态"`
	Id     int  `json:"id" v:"required|min:1"`
	Status *int `json:"status" v:"in:0,1"`
}
type RoleChangeStatusRes struct{}
