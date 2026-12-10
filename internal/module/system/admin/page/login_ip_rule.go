package page

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/internal/dao"
	adminAuth "github.com/happyqu/gfcraft/internal/module/system/service/admin/auth"
	"github.com/happyqu/gfcraft/utils/exception"
)

type LoginIPRulePage struct{ adminx.BasePage }

func NewLoginIPRulePage() *LoginIPRulePage {
	return &LoginIPRulePage{
		BasePage: adminx.NewBasePage("sys:loginIpRule").
			WithTitle("登录 IP 限制").
			WithDao(dao.SysLoginIpRule),
	}
}

func (p *LoginIPRulePage) Grid() *adminx.Grid {
	cols := dao.SysLoginIpRule.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.RuleType, "规则类型").Tag(loginIPRuleTypeOptions()).Width(110)
	grid.Column(cols.IpRule, "IP / CIDR").MinWidth(180)
	grid.Column(cols.Description, "说明").MinWidth(220)
	grid.Column(cols.Status, "状态").Tag(loginIPRuleStatusOptions()).Width(90)
	grid.Column(cols.CreatedAt, "创建时间").Width(180)
	grid.Column(cols.UpdatedAt, "更新时间").Width(180).Hide()
	grid.DefaultSort(dao.SysLoginIpRule.Columns().Id, "desc")
	return grid
}

func (p *LoginIPRulePage) Filter() *adminx.Filter {
	cols := dao.SysLoginIpRule.Columns()
	filter := adminx.NewFilter()
	filter.Select(cols.RuleType, "规则类型").Options(loginIPRuleTypeOptions())
	filter.Text(cols.IpRule, "IP / CIDR").Like()
	filter.Select(cols.Status, "状态").Options(loginIPRuleStatusOptions())
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *LoginIPRulePage) Form() *adminx.Form {
	cols := dao.SysLoginIpRule.Columns()
	form := adminx.NewForm()
	form.Select(cols.RuleType, "规则类型").
		Options(loginIPRuleTypeOptions()).
		Default("allow").
		Required()
	form.Text(cols.IpRule, "IP / CIDR").
		Placeholder("127.0.0.1 或 192.168.1.0/24").
		Required()
	form.Textarea(cols.Description, "说明")
	form.Switch(cols.Status, "状态").ActiveValue(1).InactiveValue(0).Default(1)
	return form
}

func (p *LoginIPRulePage) Actions() *adminx.Actions {
	return adminx.NewActions().Export(false)
}

func (p *LoginIPRulePage) Hooks() *adminx.Hooks {
	return adminx.NewHooks().Submitted(func(ctx context.Context, tx gdb.TX, data adminx.FormData) error {
		cols := dao.SysLoginIpRule.Columns()
		data.Set(cols.IpRule, strings.TrimSpace(data.String(cols.IpRule)))
		data.Set(cols.RuleType, strings.TrimSpace(data.String(cols.RuleType)))
		if err := adminAuth.ValidateLoginIPRule(data.String(cols.IpRule)); err != nil {
			return exception.Error(err.Error())
		}
		ruleType := data.String(cols.RuleType)
		if ruleType != "allow" && ruleType != "deny" {
			return exception.Error("规则类型无效")
		}
		return nil
	})
}

func loginIPRuleTypeOptions() adminx.Options {
	return adminx.OptionItems(
		"allow", "白名单",
		"deny", "黑名单",
	)
}

func loginIPRuleStatusOptions() adminx.Options {
	return adminx.OptionItems(
		1, "启用",
		0, "禁用",
	)
}
