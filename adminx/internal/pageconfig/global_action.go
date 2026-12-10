package pageconfig

const (
	GlobalActionPermissionPrefix = "sys:globalAction"
	ActionScopeGlobal            = "global"
)

// GlobalActions 收集布局顶部栏使用的全局操作。
type GlobalActions struct {
	actions []*Action
}

func NewGlobalActions() *GlobalActions {
	return &GlobalActions{}
}

func (g *GlobalActions) Action(name, label string) *Action {
	action := GlobalAction(name, label)
	g.actions = append(g.actions, action)
	return action
}

func (g *GlobalActions) Items() []*Action {
	return g.actions
}

// GlobalAction 创建默认全局作用域的操作。
func GlobalAction(name, label string) *Action {
	return NewAction(name, label).Scope(ActionScopeGlobal)
}
