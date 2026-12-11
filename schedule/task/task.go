package task

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/happyqu/gfcraft/schedule/consts"
)

type Handler func(ctx context.Context) error

type RunWindow struct {
	Start string
	End   string
}

type Task struct {
	Code       string
	Name       string
	Group      string
	Cron       string
	Enabled    bool
	Mode       string
	Times      int
	NoOverlap  bool
	SingleNode bool
	Critical   bool // 关键任务可使用为其预留的并发名额。
	MaxRuntime time.Duration
	RunWindow  *RunWindow
	Envs       []string
	Remark     string
	// Deprecated: CLI execution selects a task by Code and calls its Handler.
	Command string
	Handler Handler

	ModuleDisabled bool
}

type Builder struct {
	task Task
}

// New 创建可链式配置的任务 Builder，业务模块只覆盖差异项。
// 注册器持有同一 Builder，在启动时通过 Build 生成独立的任务定义。
func New(code, name string, handler Handler) *Builder {
	return &Builder{task: Task{
		Code:       code,
		Name:       name,
		Group:      defaultGroup(code),
		Cron:       "0 * * * * *",
		Enabled:    true,
		Mode:       consts.ModeNormal,
		NoOverlap:  true,
		SingleNode: true,
		MaxRuntime: 5 * time.Minute,
		Command:    defaultCommand(code),
		Handler:    handler,
	}}
}

func BuildAll(builders ...*Builder) []Task {
	tasks := make([]Task, 0, len(builders))
	for _, builder := range builders {
		tasks = append(tasks, builder.Build())
	}
	return tasks
}

func (b *Builder) Build() Task {
	definition := b.task
	definition.Envs = slices.Clone(definition.Envs)
	if definition.RunWindow != nil {
		window := *definition.RunWindow
		definition.RunWindow = &window
	}
	return definition
}

func (b *Builder) InGroup(group string) *Builder {
	b.task.Group = group
	return b
}

func (b *Builder) Named(name string) *Builder {
	b.task.Name = name
	return b
}

func (b *Builder) Cron(expr string) *Builder {
	b.task.Cron = expr
	return b
}

func (b *Builder) EveryMinute() *Builder {
	return b.Cron("0 * * * * *")
}

func (b *Builder) EveryFiveMinutes() *Builder {
	return b.Cron("0 */5 * * * *")
}

func (b *Builder) Hourly() *Builder {
	return b.Cron("0 0 * * * *")
}

func (b *Builder) DailyAt(clock string) *Builder {
	parts := strings.Split(clock, ":")
	if len(parts) != 2 {
		return b.Cron("0 0 0 * * *")
	}
	return b.Cron(fmt.Sprintf("0 %s %s * * *", parts[1], parts[0]))
}

func (b *Builder) Enabled(enabled bool) *Builder {
	b.task.Enabled = enabled
	return b
}

func (b *Builder) Disabled() *Builder {
	b.task.Enabled = false
	return b
}

func (b *Builder) Mode(mode string) *Builder {
	b.task.Mode = mode
	return b
}

func (b *Builder) Times(times int) *Builder {
	b.task.Mode = consts.ModeTimes
	b.task.Times = times
	return b
}

func (b *Builder) AllowOverlap() *Builder {
	b.task.NoOverlap = false
	return b
}

func (b *Builder) EveryNode() *Builder {
	b.task.SingleNode = false
	return b
}

// Critical 标记关键任务；默认任务为普通任务。
func (b *Builder) Critical() *Builder {
	b.task.Critical = true
	return b
}

func (b *Builder) Timeout(duration time.Duration) *Builder {
	b.task.MaxRuntime = duration
	return b
}

func (b *Builder) Between(start, end string) *Builder {
	b.task.RunWindow = &RunWindow{Start: start, End: end}
	return b
}

func (b *Builder) Environments(envs ...string) *Builder {
	b.task.Envs = envs
	return b
}

// Deprecated: CLI execution selects a task by Code and calls its Handler.
func (b *Builder) AsCommand(command string) *Builder {
	b.task.Command = command
	return b
}

func (b *Builder) Remark(remark string) *Builder {
	b.task.Remark = remark
	return b
}

func defaultGroup(code string) string {
	group, _, ok := strings.Cut(code, ".")
	if ok && group != "" {
		return group
	}
	return "default"
}

func defaultCommand(code string) string {
	return strings.ReplaceAll(code, ".", ":")
}
