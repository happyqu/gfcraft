package v1

import "github.com/gogf/gf/v2/frame/g"

type UserListReq struct {
	g.Meta   `path:"/admin/user/list" tags:"Admin" method:"get" summary:"获取用户列表"`
	Page     int    `json:"page" v:"required|min:1"`
	PageSize int    `json:"pageSize" v:"required|min:1|max:100"`
	Username string `json:"username"`
	Status   *int   `json:"status"`
}

type UserListRes struct {
	List  interface{} `json:"list"`
	Total int         `json:"total"`
}

type UserCreateReq struct {
	g.Meta   `path:"/admin/user/create" tags:"Admin" method:"post" summary:"创建用户"`
	Username string `json:"username" v:"required|length:3,50"`
	Password string `json:"password" v:"required"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Email    string `json:"email" v:"email"`
	Phone    string `json:"phone"`
	Status   int    `json:"status" v:"in:0,1"`
	RoleIds  []int  `json:"roleIds"`
}

type UserCreateRes struct {
	Id int `json:"id"`
}

type UserUpdateReq struct {
	g.Meta            `path:"/admin/user/update" tags:"Admin" method:"put" summary:"更新用户"`
	Id                int     `json:"id" v:"required|min:1"`
	Nickname          string  `json:"nickname"`
	Avatar            string  `json:"avatar"`
	Email             string  `json:"email" v:"email"`
	Phone             string  `json:"phone"`
	IsFrozen          *int    `json:"isFrozen" v:"in:0,1"`
	PasswordChangedAt *string `json:"passwordChangedAt,omitempty"`
	Status            int     `json:"status" v:"in:0,1"`
	RoleIds           []int   `json:"roleIds"`
}

type UserUpdateRes struct{}

type UserDeleteReq struct {
	g.Meta `path:"/admin/user/delete" tags:"Admin" method:"delete" summary:"删除用户"`
	Id     int `json:"id" v:"required|min:1"`
}

type UserDeleteRes struct{}

type UserDetailReq struct {
	g.Meta `path:"/admin/user/detail" tags:"Admin" method:"get" summary:"获取用户详情"`
	Id     int `json:"id" v:"required|min:1"`
}

type UserDetailRes struct {
	User interface{} `json:"user"`
}

type UserPermissionsReq struct {
	g.Meta `path:"/admin/user/permissions" tags:"Admin" method:"get" summary:"获取用户权限"`
	Id     int `json:"id" v:"required|min:1"`
}

type UserPermissionsRes struct {
	Permissions []string `json:"permissions"`
}

type UserCurrentPermissionsReq struct {
	g.Meta `path:"/admin/user/current/permissions" tags:"Admin" method:"get" summary:"获取当前用户权限"`
}

type UserCurrentPermissionsRes struct {
	Permissions []string `json:"permissions"`
}

type UserChangePasswordReq struct {
	g.Meta      `path:"/admin/user/change-password" tags:"Admin" method:"put" summary:"修改用户密码"`
	Id          int    `json:"id" v:"required|min:1"`
	NewPassword string `json:"newPassword" v:"required"`
}

type UserChangePasswordRes struct{}

type UserCurrentChangePasswordReq struct {
	g.Meta      `path:"/admin/user/current/password" tags:"Admin" method:"put" summary:"修改当前用户密码"`
	NewPassword string `json:"newPassword" v:"required"`
}

type UserCurrentChangePasswordRes struct{}

// UserChangeStatusReq 仅修改状态，不接收资料或角色关联。
type UserChangeStatusReq struct {
	g.Meta `path:"/admin/user/status" tags:"Admin" method:"put" summary:"修改用户状态"`
	Id     int  `json:"id" v:"required|min:1"`
	Status *int `json:"status" v:"in:0,1"`
}
type UserChangeStatusRes struct{}
