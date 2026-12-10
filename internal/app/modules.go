package app

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/schedule/task"
)

// Module 声明一个业务模块。Key 是稳定的路由前缀和菜单归属。
type Module struct {
	Key           string
	Disabled      bool
	API           func(*ghttp.RouterGroup)
	Admin         func(*ghttp.RouterGroup)
	Tasks         func() []task.Task
	GlobalActions func() []*adminx.Action // 后台顶部栏操作，仅在模块启用时注册。
}

type moduleCatalog []Module

var businessModules moduleCatalog

var moduleKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

// ConfigureModules 只在进程启动前调用。未设置 Disabled 的模块默认启用。
func ConfigureModules(modules []Module) error {
	seen := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		if !moduleKeyPattern.MatchString(module.Key) {
			return fmt.Errorf("invalid module key %q", module.Key)
		}
		switch module.Key {
		case "system", "user", "role", "menu", "adminx", "global-action":
			return fmt.Errorf("module key %q is reserved by GFCraft", module.Key)
		}
		if _, ok := seen[module.Key]; ok {
			return fmt.Errorf("duplicate module key %q", module.Key)
		}
		seen[module.Key] = struct{}{}
	}
	businessModules = slices.Clone(modules)
	return nil
}
