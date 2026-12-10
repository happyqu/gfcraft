package app

import (
	systemSchedule "github.com/happyqu/gfcraft/internal/module/system/schedule"
	"github.com/happyqu/gfcraft/schedule/task"
)

// KnownTasks 汇集各业务模块的任务定义，不注册或启动任务。
// 任务编码、执行函数和默认调度规则由各模块的 schedule.Tasks 维护。
// 新增任务后执行 schedule:sync；已有任务的运行配置仍由后台维护。
func KnownTasks() []task.Task { return businessModules.tasks() }

func (modules moduleCatalog) tasks() []task.Task {
	tasks := systemSchedule.Tasks()
	for _, module := range modules {
		if module.Tasks == nil {
			continue
		}
		for _, definition := range module.Tasks() {
			definition.ModuleDisabled = module.Disabled
			tasks = append(tasks, definition)
		}
	}
	return tasks
}
