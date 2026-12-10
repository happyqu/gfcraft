package pageconfig

import (
	"fmt"
	"slices"
)

const (
	GlobalActionPermissionPrefix = "sys:globalAction"
	ActionScopeGlobal            = "global"
)

// GlobalActions 收集布局顶部栏使用的全局操作。
type GlobalActions struct {
	actions []*Action
	sealed  bool
}

func NewGlobalActions() *GlobalActions {
	return &GlobalActions{}
}

func (g *GlobalActions) Action(name, label string) *Action {
	if g.sealed {
		panic("adminx: global actions must be registered before startup")
	}
	action := GlobalAction(name, label)
	g.actions = append(g.actions, action)
	return action
}

func (g *GlobalActions) Items() []*Action {
	return slices.Clone(g.actions)
}

// Seal 校验并固定应用级操作，返回独立的 Action 定义。
// 与 Page Action 一样，启动后不应再修改 Form、Link 等配置对象。
func (g *GlobalActions) Seal() ([]*Action, error) {
	if g.sealed {
		return nil, fmt.Errorf("adminx: global actions already sealed")
	}
	g.sealed = true
	if err := ValidateActionRoutes(g.actions); err != nil {
		return nil, err
	}
	actions := make([]*Action, 0, len(g.actions))
	for _, action := range g.actions {
		if action.ScopeValue != ActionScopeGlobal {
			return nil, fmt.Errorf("adminx: global action %q must use global scope", action.Name)
		}
		definition := *action
		actions = append(actions, &definition)
	}
	return actions, nil
}

// GlobalAction 创建默认全局作用域的操作。
func GlobalAction(name, label string) *Action {
	return NewAction(name, label).Scope(ActionScopeGlobal)
}
