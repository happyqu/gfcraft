package engine

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gcron"
)

func closeScheduler(t *testing.T, s *Scheduler) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestShutdownWaitsForActualHandlerAndRejectsNewWork(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	started, release, completed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	task := normalizeTask(Task{Code: "drain", Handler: func(context.Context) error {
		close(started)
		<-release
		return nil
	}})
	go func() { s.dispatchSync(context.Background(), task, TriggerManual); close(completed) }()
	<-started
	// The handler outlives a first shutdown deadline; a later waiter can still drain it.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := s.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown = %v", err)
	}
	if result := s.dispatchSync(context.Background(), task, TriggerManual); result.message != "shutting_down" {
		t.Fatalf("new work admitted: %+v", result)
	}
	close(release)
	<-completed
	closeScheduler(t, s)
}

func TestShutdownDoesNotStopOtherCronUsers(t *testing.T) {
	s := NewScheduler()
	const name = "schedule_shutdown_unrelated"
	if _, err := gcron.Add(context.Background(), "0 0 1 1 * *", func(context.Context) {}, name); err != nil {
		t.Fatal(err)
	}
	defer gcron.Remove(name)
	closeScheduler(t, s)
	if gcron.Search(name) == nil {
		t.Fatal("executor removed another component's cron")
	}
	// An isolated executor remains independently usable after the first exits.
	other := NewScheduler()
	task := normalizeTask(Task{Code: "other", Cron: "0 0 1 1 * *", Enabled: true, Handler: func(context.Context) error { return nil }})
	other.Register(task)
	if err := other.applyConfig(context.Background(), configFromTask(task)); err != nil {
		t.Fatal(err)
	}
	if !other.IsScheduled(task.Code) {
		t.Fatal("other executor was stopped")
	}
	closeScheduler(t, other)
}

func TestManualAndCronExecutionShareNoOverlapGuard(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	started, release, completed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	task := normalizeTask(Task{Code: "overlap", Enabled: true, NoOverlap: true, Handler: func(context.Context) error {
		close(started)
		<-release
		return nil
	}})
	go func() { s.dispatchSync(context.Background(), task, TriggerSchedule); close(completed) }()
	<-started
	result := s.dispatchSync(context.Background(), task, TriggerManual)
	close(release)
	<-completed
	closeScheduler(t, s)
	if result.status != StatusSkipped || result.message != "already_running" {
		t.Fatalf("overlap = %+v", result)
	}
}

func TestRefreshKeepsUnchangedTimersAndAppliesOtherTasksAfterError(t *testing.T) {
	s := NewScheduler()
	s.cron.Stop()
	defer closeScheduler(t, s)
	a := normalizeTask(Task{Code: "a", Cron: "0 0 1 1 * *", Enabled: true, Mode: ModeTimes, Times: 2, Handler: func(context.Context) error { return nil }})
	b := a
	b.Code = "b"
	s.Register(a)
	s.Register(b)
	configs := map[string]taskConfig{"a": configFromTask(a), "b": configFromTask(b)}
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatal(err)
	}
	original := s.scheduledEntry("a")
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatal(err)
	}
	if s.scheduledEntry("a") != original {
		t.Fatal("unchanged config reset limited-run timer")
	}
	invalid, disabled := configs["a"], configs["b"]
	invalid.Cron = "invalid"
	disabled.Enabled = false
	configs["a"], configs["b"] = invalid, disabled
	if err := s.reconcile(context.Background(), configs); err == nil {
		t.Fatal("invalid cron accepted")
	}
	if s.IsScheduled("a") || s.IsScheduled("b") {
		t.Fatal("stale/disabled timer left running")
	}
	configs["a"] = configFromTask(a)
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatal(err)
	}
	// 配置缺失时按代码默认值补登记，不报错，也不再调度该任务直到下轮刷新读到配置。
	previousRegister := registerMissingTask
	registerMissingTask = func(context.Context, Task) (taskConfig, error) {
		return configFromTask(a), nil
	}
	defer func() { registerMissingTask = previousRegister }()
	delete(configs, "a")
	if err := s.reconcile(context.Background(), configs); err != nil {
		t.Fatalf("missing config should be auto registered: %v", err)
	}
	if !s.IsScheduled("a") {
		t.Fatal("auto registered task should be scheduled")
	}
}

func TestDisabledModuleDoesNotScheduleOrExecuteTask(t *testing.T) {
	s := NewScheduler()
	s.cron.Stop()
	defer closeScheduler(t, s)
	ctx := context.Background()
	definition := normalizeTask(Task{
		Code: "test.disabled", Cron: "0 0 1 1 * *", Enabled: true, ModuleDisabled: true,
		Handler: func(context.Context) error { t.Fatal("disabled task executed"); return nil },
	})
	configs := map[string]taskConfig{definition.Code: configFromTask(definition)}
	s.Register(definition)
	if err := s.reconcile(ctx, configs); err != nil || s.IsScheduled(definition.Code) {
		t.Fatalf("disabled module scheduled: %v", err)
	}
	if err := s.RunNow(ctx, definition.Code); err != errTaskModuleDisabled {
		t.Fatalf("run now: %v", err)
	}
	definition.ModuleDisabled = false
	s.Register(definition)
	if err := s.reconcile(ctx, configs); err != nil || !s.IsScheduled(definition.Code) {
		t.Fatalf("re-enabled module did not preserve task configuration: %v", err)
	}
}

func TestUnpreparedExecutorCannotRun(t *testing.T) {
	s := NewScheduler()
	defer closeScheduler(t, s)
	if err := s.RunNow(context.Background(), "unknown"); err == nil {
		t.Fatal("unprepared execution accepted")
	}
}

func TestValidateScheduleConfig(t *testing.T) {
	for _, tc := range []struct {
		cron, mode     string
		times, timeout int
		valid          bool
	}{
		{"0 * * * * *", ModeNormal, 0, 30, true},
		{"0 * * * * *", ModeTimes, 2, 30, true},
		{"invalid", ModeNormal, 0, 30, false},
		{"0 * * * * *", ModeTimes, 0, 30, false},
		{"0 * * * * *", "invalid", 0, 30, false},
		{"0 * * * * *", ModeNormal, 0, 0, false},
	} {
		if err := Validate(tc.cron, tc.mode, tc.times, tc.timeout); (err == nil) != tc.valid {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}

func TestCooperativeDeadlineIsRecordedAsTimeout(t *testing.T) {
	withNoopScheduleRecorders(t)
	s := NewScheduler()
	task := normalizeTask(Task{Code: "timeout", MaxRuntime: time.Millisecond, Handler: func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}})
	result := s.dispatchSync(context.Background(), task, TriggerManual)
	closeScheduler(t, s)
	if result.status != StatusTimeout {
		t.Fatalf("result = %+v", result)
	}
}

func TestAllCronModesPreserveSingleton(t *testing.T) {
	for _, mode := range []string{ModeNormal, ModeOnce, ModeTimes} {
		t.Run(mode, func(t *testing.T) {
			s := NewScheduler()
			s.cron.Stop()
			defer closeScheduler(t, s)
			task := normalizeTask(Task{Code: mode, Enabled: true, Mode: mode, Times: 2, NoOverlap: true, Handler: func(context.Context) error { return nil }})
			s.Register(task)
			if err := s.applyConfig(context.Background(), configFromTask(task)); err != nil {
				t.Fatal(err)
			}
			if entry := s.scheduledEntry(mode); entry == nil || !entry.IsSingleton() {
				t.Fatal("mode lost singleton behavior")
			}
		})
	}
}

func TestReloadRunningTaskKeepsReplacementRemovable(t *testing.T) {
	withNoopScheduleRecorders(t)
	for _, mode := range []string{ModeNormal, ModeOnce, ModeTimes} {
		t.Run(mode, func(t *testing.T) {
			s := NewScheduler()
			started, release := make(chan struct{}), make(chan struct{})
			var releaseOnce sync.Once
			var runs atomic.Int32
			t.Cleanup(func() {
				releaseOnce.Do(func() { close(release) })
				closeScheduler(t, s)
			})
			task := normalizeTask(Task{
				Code: "reload-running", Cron: "* * * * * *", Enabled: true,
				Mode: mode, Times: 2, NoOverlap: true, MaxRuntime: 10 * time.Second,
				Handler: func(context.Context) error {
					if runs.Add(1) == 1 {
						close(started)
						<-release
					}
					return nil
				},
			})
			s.Register(task)
			cfg := configFromTask(task)
			configs := map[string]taskConfig{task.Code: cfg}
			if err := s.reconcile(context.Background(), configs); err != nil {
				t.Fatal(err)
			}
			old := s.scheduled[task.Code]
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("cron handler did not start")
			}
			// 暂停新的触发，让断言只观察旧回调的清理；正在运行的处理器不受影响。
			s.cron.Stop()

			// 处理器仍在运行时重载，必须创建独立于旧回调的新注册。
			cfg.MaxRuntimeSeconds++
			configs[task.Code] = cfg
			if err := s.reconcile(context.Background(), configs); err != nil {
				t.Fatal(err)
			}
			replacement := s.scheduledEntry(task.Code)
			if replacement == nil || replacement.Name == old.Name {
				t.Fatal("reload reused the running registration")
			}
			releaseOnce.Do(func() { close(release) })
			// 等待整个 gcron 回调退出，包括其内部按名称执行的 Close。
			wait := s.cron.StopGracefullyNonBlocking()
			select {
			case <-wait.Done():
			case <-time.After(5 * time.Second):
				t.Fatal("old cron callback did not exit")
			}
			if s.scheduledEntry(task.Code) != replacement {
				t.Fatal("old callback removed the replacement registration")
			}
			if size := s.cron.Size(); size != 1 {
				t.Fatalf("cron registrations = %d, want 1", size)
			}

			cfg.Enabled = false
			configs[task.Code] = cfg
			if err := s.reconcile(context.Background(), configs); err != nil {
				t.Fatal(err)
			}
			if s.IsScheduled(task.Code) || s.cron.Size() != 0 || replacement.Status() != gcron.StatusClosed {
				t.Fatal("disabled replacement still has a live timer")
			}
			before := runs.Load()
			s.cron.Start()
			time.Sleep(1200 * time.Millisecond)
			if runs.Load() != before {
				t.Fatal("task executed again after being disabled")
			}
		})
	}
}
