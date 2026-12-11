package engine

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gcron"

	"github.com/happyqu/gfcraft/utils/exception"
)

type Scheduler struct {
	mu             sync.RWMutex
	tasks          map[string]Task
	sem            chan struct{}
	normalSem      chan struct{}
	normalFirst    bool // only accessed by the request polling goroutine
	config         RuntimeConfig
	redisLockGroup string
	redisLockReady bool
	// quietDB 用于调度轮询与心跳这类高频后台查询，避免 debug SQL 淹没终端。
	quietDB   gdb.DB
	quietOnce sync.Once
	// lifecycle serializes admission with shutdown before waiting for work.
	lifecycle  sync.Mutex
	stopping   bool
	ready      bool
	work       sync.WaitGroup
	stopOnce   sync.Once
	stopDone   chan struct{}
	pollCancel context.CancelFunc
	cron       *gcron.Cron
	refreshMu  sync.Mutex
	// scheduled 按任务编码跟踪当前注册；每次注册的 cron 名称独立生成。
	// 与 applied 一样，由 refreshMu 保护，旧回调只能清理自己的注册。
	scheduled map[string]*gcron.Entry
	applied   map[string]taskConfig
	running   map[string]int
}

var defaultScheduler = NewScheduler()

var errTaskModuleDisabled = errors.New("计划任务所属模块已停用")

func (s *Scheduler) CheckTaskModule(code string) error {
	if definition, ok := s.Task(code); ok && definition.ModuleDisabled {
		return errTaskModuleDisabled
	}
	return nil
}

func Default() *Scheduler {
	return defaultScheduler
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		tasks: map[string]Task{},
		config: RuntimeConfig{
			Enabled:          true,
			MaxConcurrent:    5,
			WhenBusy:         WhenBusySkip,
			BusyWaitTimeout:  30 * time.Second,
		},
		sem:            make(chan struct{}, 5),
		normalSem:      make(chan struct{}, 5),
		redisLockGroup: "default",
		stopDone:       make(chan struct{}),
		cron:           gcron.New(),
		scheduled:      map[string]*gcron.Entry{},
		applied:        map[string]taskConfig{},
		running:        map[string]int{},
	}
}

func Register(task Task) {
	defaultScheduler.Register(task)
}

func (s *Scheduler) Register(task Task) {
	task = normalizeTask(task)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.Code] = task
}

func (s *Scheduler) Task(code string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[code]
	return task, ok
}

func (s *Scheduler) Tasks() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		items = append(items, task)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Group == items[j].Group {
			return items[i].Code < items[j].Code
		}
		return items[i].Group < items[j].Group
	})
	return items
}

// SetRuntimeConfig 在任务注册完成、执行器启动前初始化并发限制。
func (s *Scheduler) SetRuntimeConfig(config RuntimeConfig) {
	if config.MaxConcurrent <= 0 {
		config.MaxConcurrent = 5
	}
	if config.WhenBusy == "" {
		config.WhenBusy = WhenBusySkip
	}
	if config.BusyWaitTimeout <= 0 {
		config.BusyWaitTimeout = 30 * time.Second
	}
	config.CriticalReserved = max(0, min(config.CriticalReserved, config.MaxConcurrent-1))
	if config.CriticalReserved > 0 {
		hasCritical := false
		for _, definition := range s.Tasks() {
			// Enabled 和 Envs 可以由运行配置调整，不能以代码默认值决定是否预留。
			if definition.Critical && !definition.ModuleDisabled {
				hasCritical = true
				break
			}
		}
		if !hasCritical {
			config.CriticalReserved = 0
		}
	}
	s.config = config
	s.sem = make(chan struct{}, config.MaxConcurrent)
	s.normalSem = make(chan struct{}, config.MaxConcurrent-config.CriticalReserved)
}

func (s *Scheduler) SetRedisLockGroup(group string) {
	if group == "" {
		group = "default"
	}
	s.redisLockGroup = group
	s.redisLockReady = true
}

func normalizeTask(task Task) Task {
	// 以下 panic 是注册期的编程错误，不用业务错误类型，避免被 recover 后误判为业务异常。
	if task.Code == "" {
		panic(fmt.Errorf("schedule task code is required"))
	}
	if task.Name == "" {
		task.Name = task.Code
	}
	if task.Cron == "" {
		task.Cron = "0 * * * * *"
	}
	if task.Mode == "" {
		task.Mode = ModeNormal
	}
	if task.MaxRuntime <= 0 {
		task.MaxRuntime = 5 * time.Minute
	}
	if task.Handler == nil && task.Command != "" {
		command := task.Command
		task.Handler = func(ctx context.Context) error {
			return exception.Errorf("schedule command %q has no handler bound", command)
		}
	}
	if task.Handler == nil {
		panic(fmt.Errorf("schedule task %q handler is required", task.Code))
	}
	return task
}
