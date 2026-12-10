package gfcraft

import (
	"slices"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/schedule/task"
)

// Option 配置应用启动参数。
type Option func(*runOptions)

type runOptions struct {
	modules []Module
}

func resolveOptions(opts ...Option) runOptions {
	var options runOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return options
}

// WithModules 按声明顺序添加业务模块，可多次调用。
func WithModules(modules ...Module) Option {
	modules = slices.Clone(modules)
	return func(options *runOptions) {
		options.modules = append(options.modules, modules...)
	}
}

// WithModule 直接添加一个使用函数式选项声明的业务模块。
func WithModule(key string, opts ...ModuleOption) Option {
	return WithModules(NewModule(key, opts...))
}

// ModuleOption 配置单个业务模块；不会执行路由、任务或全局操作的注册函数。
type ModuleOption func(*Module)

// NewModule 创建业务模块。模块标识在应用启动时统一校验。
func NewModule(key string, opts ...ModuleOption) Module {
	module := Module{Key: key}
	for _, opt := range opts {
		if opt != nil {
			opt(&module)
		}
	}
	return module
}

func WithAPI(register func(*ghttp.RouterGroup)) ModuleOption {
	return func(module *Module) {
		module.API = register
	}
}

func WithAdmin(register func(*ghttp.RouterGroup)) ModuleOption {
	return func(module *Module) {
		module.Admin = register
	}
}

func WithTasks(tasks func() []task.Task) ModuleOption {
	return func(module *Module) {
		module.Tasks = tasks
	}
}

func WithGlobalActions(actions func() []*adminx.Action) ModuleOption {
	return func(module *Module) {
		module.GlobalActions = actions
	}
}

func WithDisabled(disabled bool) ModuleOption {
	return func(module *Module) {
		module.Disabled = disabled
	}
}
