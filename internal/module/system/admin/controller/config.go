package controller

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
)

type ConfigController struct{}

func NewConfig() *ConfigController {
	return &ConfigController{}
}

func (c *ConfigController) AdminConfig(ctx context.Context, req *v1.AdminConfigReq) (*v1.AdminConfigRes, error) {
	title := strings.TrimSpace(g.Cfg().MustGet(ctx, "adminx.title", "管理系统").String())
	if title == "" {
		title = "管理系统"
	}
	policy, err := password.CurrentPolicy(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.AdminConfigRes{
		ForgotPasswordEnabled: auth.ForgotPasswordEnabled(ctx),
		Env:                   g.Cfg().MustGet(ctx, "app.env").String(),
		EnvName:               strings.TrimSpace(g.Cfg().MustGet(ctx, "app.envName", "").String()),
		Title:                 title,
		Logo:                  strings.TrimSpace(g.Cfg().MustGet(ctx, "adminx.logo", "").String()),
		MenuSearch:            g.Cfg().MustGet(ctx, "adminx.menuSearch", true).Bool(),
		PasswordPolicy: v1.AdminPasswordPolicy{
			MinLength: policy.MinLength,
			MaxLength: policy.MaxLength,
			Help:      policy.Help(),
		},
	}, nil
}
