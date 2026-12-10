package v1

import "github.com/gogf/gf/v2/frame/g"

type MenuListReq struct {
	g.Meta `path:"/admin/menu/list" tags:"Admin" method:"get" summary:"获取菜单列表"`
}

type MenuListRes struct {
	List interface{} `json:"list"`
}

type UserMenuReq struct {
	g.Meta `path:"/admin/menu/user" tags:"Admin" method:"get" summary:"获取用户菜单"`
}

type UserMenuRes struct {
	List            interface{} `json:"list"`
	DisabledModules []string    `json:"disabledModules,omitempty"`
}

type MenuCreateReq struct {
	g.Meta    `path:"/admin/menu/create" tags:"Admin" method:"post" summary:"创建菜单"`
	ParentId  int    `json:"parentId"`
	Name      string `json:"name" v:"required|length:2,50"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Perms     string `json:"perms"`
	Icon      string `json:"icon"`
	Type      int    `json:"type" v:"in:1,2,3,4"`
	OrderNum  int    `json:"orderNum"`
	Status    int    `json:"status" v:"in:0,1"`
}

type MenuCreateRes struct {
	Id int `json:"id"`
}

type MenuUpdateReq struct {
	g.Meta    `path:"/admin/menu/update" tags:"Admin" method:"put" summary:"更新菜单"`
	Id        int    `json:"id" v:"required|min:1"`
	ParentId  int    `json:"parentId"`
	Name      string `json:"name" v:"required|length:2,50"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Perms     string `json:"perms"`
	Icon      string `json:"icon"`
	Type      int    `json:"type" v:"in:0,1,2,3,4"`
	OrderNum  int    `json:"orderNum"`
	Status    int    `json:"status" v:"in:0,1"`
}

type MenuUpdateRes struct{}

type MenuReorderReq struct {
	g.Meta   `path:"/admin/menu/reorder" tags:"Admin" method:"put" summary:"调整同级菜单排序"`
	ParentId int    `json:"parentId" v:"min:0"`
	Id       int    `json:"id" v:"required|min:1"`
	TargetId int    `json:"targetId" v:"required|min:1"`
	Position string `json:"position" v:"required|in:before,after"`
}

type MenuReorderRes struct{}

type MenuDeleteReq struct {
	g.Meta `path:"/admin/menu/delete" tags:"Admin" method:"delete" summary:"删除菜单及其子菜单"`
	Id     int `json:"id" v:"required|min:1"`
}

type MenuDeleteRes struct{}

type MenuDetailReq struct {
	g.Meta `path:"/admin/menu/detail" tags:"Admin" method:"get" summary:"获取菜单详情"`
	Id     int `json:"id" v:"required|min:1"`
}

type MenuDetailRes struct {
	Menu interface{} `json:"menu"`
}

type MenuRoleItem struct {
	Id          int      `json:"id"`
	Name        string   `json:"name"`
	Code        string   `json:"code"`
	Status      int      `json:"status"`
	Selected    bool     `json:"selected"`
	Super       bool     `json:"super"`
	Permissions []string `json:"permissions"`
}

type MenuRolesReq struct {
	g.Meta `path:"/admin/menu/roles" tags:"Admin" method:"get" summary:"获取菜单关联角色"`
	Id     int `json:"id" v:"required|min:1"`
}

type MenuRolesRes struct {
	List            []*MenuRoleItem `json:"list"`
	SelectedRoleIds []int           `json:"selectedRoleIds"`
}

type MenuAssignRolesReq struct {
	g.Meta          `path:"/admin/menu/assign-roles" tags:"Admin" method:"put" summary:"为菜单分配角色"`
	Id              int                       `json:"id" v:"required|min:1"`
	RoleIds         []int                     `json:"roleIds"`
	RolePermissions []*MenuRolePermissionItem `json:"rolePermissions"`
}

type MenuAssignRolesRes struct{}

type MenuRolePermissionItem struct {
	RoleId      int      `json:"roleId"`
	Permissions []string `json:"permissions"`
}

type MenuExportReq struct {
	g.Meta `path:"/admin/menu/export" tags:"Admin" method:"get" summary:"导出菜单数据"`
	Format string `json:"format" v:"in:json,csv" d:"json"`
	Id     int    `json:"id"`
}

type MenuExportRes struct{}

type MenuQuickCreateReq struct {
	g.Meta   `path:"/admin/menu/quick-create" tags:"Admin" method:"post" summary:"快速创建菜单"`
	Title    string                 `json:"title" v:"required|length:2,50"`
	Icon     string                 `json:"icon"`
	OrderNum int                    `json:"orderNum"`
	Status   *int                   `json:"status"`
	Sub      []*MenuQuickCreateItem `json:"sub" v:"required"`
}

type MenuQuickCreateItem struct {
	Title       string                 `json:"title" v:"required|length:2,50"`
	Uri         string                 `json:"uri" v:"required"`
	PermsPrefix string                 `json:"permsPrefix" v:"required"`
	Icon        string                 `json:"icon"`
	OrderNum    int                    `json:"orderNum"`
	Status      *int                   `json:"status"`
	Sub         []*MenuQuickCreateItem `json:"sub"`
}

type MenuQuickCreateRes struct {
	RootId  int                    `json:"rootId"`
	Created []*MenuQuickCreateNode `json:"created"`
	Skipped []*MenuQuickCreateNode `json:"skipped"`
}

type MenuQuickCreateNode struct {
	Id       int    `json:"id"`
	ParentId int    `json:"parentId"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Perms    string `json:"perms"`
	Icon     string `json:"icon"`
	Type     int    `json:"type"`
	Status   int    `json:"status"`
}
