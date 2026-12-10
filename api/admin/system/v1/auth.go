package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta   `path:"/admin/login" tags:"Admin" method:"post" summary:"管理员登录"`
	Username string `json:"username" v:"required|length:3,50"`
	Password string `json:"password" v:"required|length:6,100"`
}

type LoginRes struct {
	Token    string      `json:"token"`
	UserInfo interface{} `json:"userInfo"`
}

type LogoutReq struct {
	g.Meta `path:"/admin/logout" tags:"Admin" method:"post" summary:"管理员登出"`
}

type LogoutRes struct{}
