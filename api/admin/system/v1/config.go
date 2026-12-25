package v1

import "github.com/gogf/gf/v2/frame/g"

type AdminConfigReq struct {
	g.Meta `path:"/admin/config" tags:"Admin" method:"get" summary:"管理后台配置"`
}

type AdminConfigRes struct {
	ForgotPasswordEnabled bool                `json:"forgotPasswordEnabled"`
	Env                   string              `json:"env"`
	EnvName               string              `json:"envName"`
	Title                 string              `json:"title"`
	Logo                  string              `json:"logo"`
	MenuSearch            bool                `json:"menuSearch"`
	PasswordPolicy        AdminPasswordPolicy `json:"passwordPolicy"`
}

type AdminPasswordPolicy struct {
	MinLength int    `json:"minLength"`
	MaxLength int    `json:"maxLength"`
	Help      string `json:"help,omitempty"`
}
