package casbin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

const casbinRuleFieldCount = 6

type goFrameAdapter struct {
	context   context.Context
	effective bool
}

type casbinRuleLine struct {
	Ptype string `orm:"ptype"`
	V0    string `orm:"v0"`
	V1    string `orm:"v1"`
	V2    string `orm:"v2"`
	V3    string `orm:"v3"`
	V4    string `orm:"v4"`
	V5    string `orm:"v5"`
}

// NewGoFrameAdapter 创建保留调用方上下文的 GoFrame 权限存储适配器。
func NewGoFrameAdapter(ctx context.Context) persist.Adapter {
	return &goFrameAdapter{context: ctx}
}

func (a *goFrameAdapter) ctx() context.Context {
	if a.context != nil {
		return a.context
	}
	return context.Background()
}

func (a *goFrameAdapter) LoadPolicy(m model.Model) error {
	ctx := a.ctx()
	if a.effective {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}
	var lines []casbinRuleLine
	if err := dao.CasbinRule.Ctx(ctx).
		Fields("ptype", "v0", "v1", "v2", "v3", "v4", "v5").
		OrderAsc(dao.CasbinRule.Columns().Id).
		Scan(&lines); err != nil {
		return err
	}

	var roles []*entity.SysRole
	if a.effective {
		if err := dao.SysRole.Ctx(ctx).Scan(&roles); err != nil {
			return err
		}
	}
	active := activeAdminRoles(roles)
	for _, line := range lines {
		// 保留禁用角色的授权数据，但从在线鉴权模型中排除它们的关联。
		if a.effective && line.Ptype == "g" && strings.HasPrefix(line.V1, "role:admin:") && !active[line.V1] {
			continue
		}
		// 后台主体和角色只加载完整的后台权限码。
		if a.effective && line.Ptype == "p" && (strings.HasPrefix(line.V0, "role:admin:") || strings.HasPrefix(line.V0, "admin:user:")) && !strings.HasPrefix(line.V1, "admin:") {
			continue
		}
		if err := persist.LoadPolicyLine(line.String(), m); err != nil {
			return err
		}
	}
	return nil
}

func activeAdminRoles(roles []*entity.SysRole) map[string]bool {
	active := make(map[string]bool)
	for _, role := range roles {
		if strings.HasPrefix(role.Code, "admin:") {
			active[roleKey(role.Code)] = role.Status == 1
		}
	}
	return active
}

func (a *goFrameAdapter) SavePolicy(m model.Model) error {
	return dao.CasbinRule.Transaction(a.ctx(), func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx).Where("1=1").Delete(); err != nil {
			return err
		}

		lines := make([]gdb.Map, 0)
		for ptype, ast := range m["p"] {
			for _, rule := range ast.Policy {
				lines = append(lines, savePolicyLine(ptype, rule))
			}
		}
		for ptype, ast := range m["g"] {
			for _, rule := range ast.Policy {
				lines = append(lines, savePolicyLine(ptype, rule))
			}
		}
		if len(lines) == 0 {
			return nil
		}

		_, err := tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx).Data(lines).InsertIgnore()
		return err
	})
}

func (a *goFrameAdapter) AddPolicy(sec string, ptype string, rule []string) error {
	_, err := dao.CasbinRule.Ctx(a.ctx()).Data(savePolicyLine(ptype, rule)).InsertIgnore()
	return err
}

func (a *goFrameAdapter) AddPolicies(sec string, ptype string, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}

	lines := make([]gdb.Map, 0, len(rules))
	for _, rule := range rules {
		lines = append(lines, savePolicyLine(ptype, rule))
	}
	_, err := dao.CasbinRule.Ctx(a.ctx()).Data(lines).InsertIgnore()
	return err
}

func (a *goFrameAdapter) RemovePolicy(sec string, ptype string, rule []string) error {
	_, err := applyRuleWhere(dao.CasbinRule.Ctx(a.ctx()), ptype, rule).Delete()
	return err
}

func (a *goFrameAdapter) RemovePolicies(sec string, ptype string, rules [][]string) error {
	if len(rules) == 0 {
		return nil
	}

	return dao.CasbinRule.Transaction(a.ctx(), func(ctx context.Context, tx gdb.TX) error {
		for _, rule := range rules {
			if _, err := applyRuleWhere(tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx), ptype, rule).Delete(); err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *goFrameAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	m, err := applyFilteredWhere(dao.CasbinRule.Ctx(a.ctx()), ptype, fieldIndex, fieldValues...)
	if err != nil {
		return err
	}
	_, err = m.Delete()
	return err
}

func (a *goFrameAdapter) UpdatePolicy(sec string, ptype string, oldRule, newRule []string) error {
	_, err := applyRuleWhere(dao.CasbinRule.Ctx(a.ctx()), ptype, oldRule).Data(savePolicyLine(ptype, newRule)).Update()
	return err
}

func (a *goFrameAdapter) UpdatePolicies(sec string, ptype string, oldRules, newRules [][]string) error {
	if len(oldRules) != len(newRules) {
		return fmt.Errorf("oldRules and newRules should have the same length")
	}

	return dao.CasbinRule.Transaction(a.ctx(), func(ctx context.Context, tx gdb.TX) error {
		for i := range oldRules {
			if _, err := applyRuleWhere(tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx), ptype, oldRules[i]).
				Data(savePolicyLine(ptype, newRules[i])).
				Update(); err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *goFrameAdapter) UpdateFilteredPolicies(sec string, ptype string, newRules [][]string, fieldIndex int, fieldValues ...string) ([][]string, error) {
	oldRules := make([][]string, 0)

	err := dao.CasbinRule.Transaction(a.ctx(), func(ctx context.Context, tx gdb.TX) error {
		m, err := applyFilteredWhere(tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx), ptype, fieldIndex, fieldValues...)
		if err != nil {
			return err
		}

		var oldLines []casbinRuleLine
		if err = m.Scan(&oldLines); err != nil {
			return err
		}
		for _, line := range oldLines {
			oldRules = append(oldRules, line.Rule())
		}

		if _, err = m.Delete(); err != nil {
			return err
		}
		if len(newRules) == 0 {
			return nil
		}

		lines := make([]gdb.Map, 0, len(newRules))
		for _, rule := range newRules {
			lines = append(lines, savePolicyLine(ptype, rule))
		}
		_, err = tx.Model(dao.CasbinRule.Table()).Safe().Ctx(ctx).Data(lines).InsertIgnore()
		return err
	})

	return oldRules, err
}

func savePolicyLine(ptype string, rule []string) gdb.Map {
	line := gdb.Map{"ptype": ptype}
	for i := 0; i < casbinRuleFieldCount; i++ {
		value := ""
		if i < len(rule) {
			value = rule[i]
		}
		line[fmt.Sprintf("v%d", i)] = value
	}
	return line
}

func applyRuleWhere(m *gdb.Model, ptype string, rule []string) *gdb.Model {
	m = m.Where("ptype", ptype)
	for i := 0; i < casbinRuleFieldCount && i < len(rule); i++ {
		if rule[i] != "" {
			m = m.Where(fmt.Sprintf("v%d", i), rule[i])
		}
	}
	return m
}

func applyFilteredWhere(m *gdb.Model, ptype string, fieldIndex int, fieldValues ...string) (*gdb.Model, error) {
	m = m.Where("ptype", ptype)
	if fieldIndex == -1 {
		return m, nil
	}
	if fieldIndex < 0 || fieldIndex >= casbinRuleFieldCount {
		return nil, fmt.Errorf("fieldIndex should be between 0 and %d", casbinRuleFieldCount-1)
	}
	if len(fieldValues) == 0 {
		return m, nil
	}
	if fieldIndex+len(fieldValues) > casbinRuleFieldCount {
		return nil, fmt.Errorf("fieldValues exceeds casbin rule fields")
	}
	if allEmpty(fieldValues) {
		return nil, errors.New(`the query field cannot all be empty string ("")`)
	}

	for i, value := range fieldValues {
		if value != "" {
			m = m.Where(fmt.Sprintf("v%d", fieldIndex+i), value)
		}
	}
	return m, nil
}

func allEmpty(values []string) bool {
	for _, value := range values {
		if value != "" {
			return false
		}
	}
	return true
}

func (r casbinRuleLine) String() string {
	values := append([]string{r.Ptype}, r.Rule()...)
	return strings.Join(values, ", ")
}

func (r casbinRuleLine) Rule() []string {
	values := []string{r.V0, r.V1, r.V2, r.V3, r.V4, r.V5}
	for len(values) > 0 && values[len(values)-1] == "" {
		values = values[:len(values)-1]
	}
	return values
}
