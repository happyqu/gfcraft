package app

import (
	"fmt"
	"regexp"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/schedule/task"
)

// Module 是启动前的模块注册器，不直接挂载路由或启动任务。
type Module struct {
	owner    *registry
	key      string
	disabled bool
	api      func(*ghttp.RouterGroup)
	admin    func(*ghttp.RouterGroup)
	tasks    []*task.Builder
}

func (m *Module) requireOpen() {
	if m == nil || m.owner == nil {
		panic("gfcraft: use RegisterModule to register a module")
	}
	m.owner.requireOpen()
}

// API 注册模块 API 路由，启动后挂载到 /api/<key>。
func (m *Module) API(register func(*ghttp.RouterGroup)) {
	m.requireOpen()
	if register == nil || m.api != nil {
		panic(fmt.Sprintf("gfcraft: module %q requires one API registration function", m.key))
	}
	m.api = register
}

// Admin 注册模块后台路由，启动后挂载到 /admin/<key>。
func (m *Module) Admin(register func(*ghttp.RouterGroup)) {
	m.requireOpen()
	if register == nil || m.admin != nil {
		panic(fmt.Sprintf("gfcraft: module %q requires one Admin registration function", m.key))
	}
	m.admin = register
}

// Task 注册任务 Builder，链式配置完成后在启动时生成任务定义。
// code 为全局唯一的完整任务编码，例如 shop.cleanup。
func (m *Module) Task(code, name string, handler task.Handler) *task.Builder {
	m.requireOpen()
	builder := task.New(code, name, handler)
	m.tasks = append(m.tasks, builder)
	return builder
}

// Disable 停用模块路由和任务，保留模块标识及任务定义。
func (m *Module) Disable() {
	m.requireOpen()
	m.disabled = true
}

// moduleDefinition 是启动时生成的运行期快照。
type moduleDefinition struct {
	Key      string
	Disabled bool
	API      func(*ghttp.RouterGroup)
	Admin    func(*ghttp.RouterGroup)
	Tasks    []task.Task
}

type moduleCatalog []moduleDefinition

var businessModules moduleCatalog

var moduleKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

func validateModules(modules []*Module) error {
	seen := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		if !moduleKeyPattern.MatchString(module.key) {
			return fmt.Errorf("invalid module key %q", module.key)
		}
		switch module.key {
		case "system", "user", "role", "menu", "runtime-log", "adminx", "global-action":
			return fmt.Errorf("module key %q is reserved by GFCraft", module.key)
		}
		if _, ok := seen[module.key]; ok {
			return fmt.Errorf("duplicate module key %q", module.key)
		}
		seen[module.key] = struct{}{}
	}
	return nil
}
