package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta      `path:"/admin/login" tags:"Admin" method:"post" summary:"管理员登录"`
	NewPassword string `json:"newPassword"`
	EmailCode   string `json:"emailCode"`
	Username    string `json:"username" v:"required|length:3,50"`
	Password    string `json:"password" v:"required|length:6,100"`
}

type LoginRes struct {
	MaskedEmail            string      `json:"maskedEmail,omitempty"`
	PasswordChangeRequired bool        `json:"passwordChangeRequired,omitempty"`
	MFARequired            bool        `json:"mfaRequired,omitempty"`
	Token                  string      `json:"token,omitempty"`
	UserInfo               interface{} `json:"userInfo,omitempty"`
}

type LogoutReq struct {
	g.Meta `path:"/admin/logout" tags:"Admin" method:"post" summary:"管理员登出"`
}

type LogoutRes struct{}

type RecoverPasswordReq struct {
	g.Meta      `path:"/admin/login/recover" method:"post" tags:"Admin" summary:"邮箱找回密码"`
	Username    string `json:"username" v:"required|length:3,50"`
	Email       string `json:"email" v:"required|email|max-length:254"`
	EmailCode   string `json:"emailCode"`
	NewPassword string `json:"newPassword"`
}
type RecoverPasswordRes struct {
	Reset bool `json:"reset"`
}
