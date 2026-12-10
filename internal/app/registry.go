package app

import (
	"errors"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/schedule/task"
)

// registry 仅在单 goroutine 的应用组装阶段使用，Run 后不允许动态注册。
type registry struct {
	modules []*Module
	actions *adminx.GlobalActions
	sealed  bool
}

func newRegistry() *registry {
	return &registry{actions: adminx.NewGlobalActions()}
}

var registrations = newRegistry()
var businessGlobalActions []*adminx.Action

func (r *registry) requireOpen() {
	if r.sealed {
		panic("gfcraft: registration must finish before Run")
	}
}

func (r *registry) registerModule(key string) *Module {
	r.requireOpen()
	module := &Module{owner: r, key: key}
	r.modules = append(r.modules, module)
	return module
}

func (r *registry) globalActions() *adminx.GlobalActions {
	r.requireOpen()
	return r.actions
}

func (r *registry) freeze() (moduleCatalog, []*adminx.Action, error) {
	if r.sealed {
		return nil, nil, errors.New("gfcraft: Run may only be called once")
	}
	r.sealed = true
	if err := validateModules(r.modules); err != nil {
		return nil, nil, err
	}
	modules := make(moduleCatalog, 0, len(r.modules))
	for _, module := range r.modules {
		modules = append(modules, moduleDefinition{
			Key:      module.key,
			Disabled: module.disabled,
			API:      module.api,
			Admin:    module.admin,
			Tasks:    task.BuildAll(module.tasks...),
		})
	}
	if err := validateTaskDefinitions(modules.tasks()); err != nil {
		return nil, nil, err
	}
	actions, err := r.actions.Seal()
	if err != nil {
		return nil, nil, err
	}
	return modules, actions, nil
}

// RegisterModule 收集模块定义，不启动服务。
func RegisterModule(key string) *Module { return registrations.registerModule(key) }

// GlobalActions 返回应用级 Action 注册器。
func GlobalActions() *adminx.GlobalActions { return registrations.globalActions() }

// FreezeRegistrations 在配置加载及命令分发前一次性校验、生成运行期定义。
func FreezeRegistrations() error {
	modules, actions, err := registrations.freeze()
	if err != nil {
		return err
	}
	businessModules = modules
	businessGlobalActions = actions
	return nil
}
