package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/redislock"
	"github.com/happyqu/gfcraft/utils/exception"
)

func Start(ctx context.Context) error {
	return defaultScheduler.Start(ctx)
}

// PrepareExecution initializes runtime dependencies without timers or DB writes.
func (s *Scheduler) PrepareExecution(ctx context.Context) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.stopping {
		return exception.Error("schedule is shutting down")
	}
	if s.ready {
		return exception.Error("schedule execution already prepared")
	}
	s.SetRuntimeConfig(loadRuntimeConfig(ctx))
	if err := s.ensureRedisLock(ctx); err != nil {
		return fmt.Errorf("initialize schedule Redis lock: %w", err)
	}
	s.ready = true
	return nil
}

func (s *Scheduler) Start(ctx context.Context) error {
	if err := s.PrepareExecution(ctx); err != nil {
		return err
	}
	if !s.beginWork() {
		return exception.Error("schedule is shutting down")
	}
	defer s.work.Done()
	if !s.config.Enabled {
		return exception.Error("schedule.enabled=false: executor is disabled")
	}
	// Check that the queue exists without counting its history.
	if _, err := dao.SysScheduleRequest.Ctx(ctx).Value("id"); err != nil {
		return err
	}
	if err := s.refresh(ctx); err != nil {
		return err
	}
	pollCtx, cancel := context.WithCancel(ctx)
	s.lifecycle.Lock()
	if s.stopping || ctx.Err() != nil {
		s.lifecycle.Unlock()
		cancel()
		return exception.Error("schedule startup cancelled")
	}
	s.pollCancel = cancel
	s.work.Add(2)
	s.lifecycle.Unlock()
	go s.poll(pollCtx)
	go s.clock(pollCtx)
	return nil
}

// applyConfig is called with refreshMu held.
func (s *Scheduler) applyConfig(base Task, cfg taskConfig) error {
	schedule, err := validateConfig(cfg)
	if err != nil {
		return err
	}
	delete(s.scheduled, base.Code)
	if cfg.Enabled {
		task := applyTaskConfig(base, cfg)
		registeredAt := time.Now().Truncate(time.Second)
		if !task.SingleNode {
			schedule.phase = registeredAt.Unix()
		}
		remaining := -1
		if limit := limitedRunMax(task.Mode, task.Times); cfg.LimitedRunGeneration == 0 && limit > 0 {
			remaining = limit
		}
		s.scheduled[base.Code] = &scheduledTask{
			task: task, schedule: schedule, generation: cfg.LimitedRunGeneration,
			lastTick: registeredAt, remaining: remaining,
		}
	}
	s.applied[base.Code] = cfg
	return nil
}

func (s *Scheduler) RunNow(ctx context.Context, code string) error {
	if err := s.CheckTaskModule(code); err != nil {
		return err
	}
	s.lifecycle.Lock()
	ready := s.ready && !s.stopping
	s.lifecycle.Unlock()
	if !ready {
		return exception.Error("schedule execution has not been prepared")
	}
	base, ok := s.Task(code)
	if !ok {
		return exception.Errorf("计划任务不存在: %s", code)
	}
	configs, err := loadTaskConfigs(dao.SysScheduleTask.Ctx(ctx).Where("code", code))
	if err != nil {
		return err
	}
	cfg, ok := configs[code]
	if !ok {
		return exception.Errorf("任务配置不存在: %s; run schedule:sync", code)
	}
	if _, err := validateConfig(cfg); err != nil {
		return err
	}
	task := applyTaskConfig(base, cfg)
	result := s.dispatchSync(ctx, task, TriggerManual)
	if result.status == StatusFailed || result.status == StatusTimeout {
		return exception.Error(firstNonEmpty(result.errText, result.message))
	}
	if result.status == StatusSkipped {
		return exception.Error(firstNonEmpty(result.message, "任务已跳过"))
	}
	return nil
}

func (s *Scheduler) dispatchSync(ctx context.Context, task Task, trigger string) runResult {
	// Manual calls have no calendar occurrence; cron callbacks use dispatchSyncAt
	// with the selected occurrence instead of the handler's eventual start time.
	return s.dispatchSyncAt(ctx, task, trigger, time.Now())
}

func (s *Scheduler) dispatchSyncAt(ctx context.Context, task Task, trigger string, triggeredAt time.Time) runResult {
	if !s.beginWork() {
		return runResult{status: StatusSkipped, message: "shutting_down"}
	}
	defer s.work.Done()
	return s.dispatch(ctx, task, trigger, triggeredAt)
}

func (s *Scheduler) dispatch(ctx context.Context, task Task, trigger string, triggeredAt time.Time) runResult {
	result, ok := s.prepareDispatch(ctx, task, trigger)
	if !ok {
		s.recordResult(ctx, task, trigger, time.Now(), result)
		return result
	}
	defer s.releaseSlot(task)
	return s.run(context.WithoutCancel(ctx), task, trigger, triggeredAt)
}

func (s *Scheduler) prepareDispatch(ctx context.Context, task Task, trigger string) (runResult, bool) {
	if result, ok := checkExecution(ctx, task, trigger); !ok {
		return result, false
	}
	if !s.acquireSlot(ctx, task) {
		return runResult{status: StatusSkipped, message: "busy"}, false
	}
	return runResult{}, true
}

// checkExecution is shared by cron, CLI and already-claimed manual requests.
func checkExecution(ctx context.Context, task Task, trigger string) (runResult, bool) {
	if task.ModuleDisabled {
		return runResult{status: StatusSkipped, message: errTaskModuleDisabled.Error()}, false
	}
	if !task.Enabled && trigger != TriggerManual {
		return runResult{status: StatusSkipped, message: "disabled"}, false
	}
	if !envAllowed(ctx, task.Envs) {
		return runResult{status: StatusSkipped, message: "env_mismatch"}, false
	}
	if !inRunWindow(task.RunWindow) {
		return runResult{status: StatusSkipped, message: "outside_window"}, false
	}
	return runResult{}, true
}

func (s *Scheduler) run(ctx context.Context, task Task, trigger string, triggeredAt time.Time) (result runResult) {
	s.lifecycle.Lock()
	if task.NoOverlap && s.running[task.Code] > 0 {
		s.lifecycle.Unlock()
		result := runResult{status: StatusSkipped, message: "already_running"}
		s.recordResult(ctx, task, trigger, time.Now(), result)
		return result
	}
	s.running[task.Code]++
	s.lifecycle.Unlock()
	defer func() {
		s.lifecycle.Lock()
		s.running[task.Code]--
		if s.running[task.Code] == 0 {
			delete(s.running, task.Code)
		}
		s.lifecycle.Unlock()
	}()
	started := time.Now()
	result = runResult{status: StatusSuccess, message: "执行成功"}
	executing := false
	var lease *redislock.Lease
	defer func() {
		if exception := recover(); exception != nil {
			result = runResult{
				status:  StatusFailed,
				message: "执行异常",
				errText: fmt.Sprint(exception),
			}
		}
		// 任务取消后仍需记录最终状态；记录本身也有独立超时。
		finishCtx, finishCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer finishCancel()
		recordLog(finishCtx, task, trigger, started, result)
		if executing {
			updateTaskStatus(finishCtx, task, result.status, firstNonEmpty(result.errText, result.message))
		}
		if lease != nil {
			if err := lease.Release(); err != nil {
				g.Log().Warningf(ctx, "schedule task %s unlock failed: %v", task.Code, err)
			}
		}
	}()

	if task.SingleNode {
		if !s.redisLockReady {
			result = runResult{status: StatusSkipped, message: "single_node_lock_unavailable"}
			return result
		}
		lockTTL := task.MaxRuntime + time.Minute
		lock, err := redislock.Lock(ctx, appconfig.RedisKey(ctx, "schedule:task:"+task.Code), lockTTL, redislock.Group(s.redisLockGroup), redislock.AutoRenew())
		if err != nil {
			if errors.Is(err, redislock.ErrBusy) {
				result = runResult{status: StatusSkipped, message: "single_node_locked"}
				return result
			}
			result = runResult{status: StatusFailed, message: "获取分布式锁失败", errText: err.Error()}
			return result
		}
		lease = lock
		if trigger == TriggerSchedule {
			// Reject stale callbacks before a marker could have expired. The marker
			// outlives the admitted delay and the configured execution timeout.
			maxDelay := s.config.BusyWaitTimeout + time.Minute
			if time.Since(triggeredAt) > maxDelay {
				return runResult{status: StatusSkipped, message: "stale_trigger"}
			}
			ttl := task.MaxRuntime + maxDelay
			key := appconfig.RedisKey(ctx, fmt.Sprintf("schedule:trigger:%s:%d", task.Code, triggeredAt.Unix()))
			claimed, err := g.Redis(s.redisLockGroup).Do(ctx, "SET", key, "1", "NX", "PX", ttl.Milliseconds())
			if err != nil {
				return runResult{status: StatusFailed, message: "记录调度触发失败", errText: err.Error()}
			}
			if claimed.String() != "OK" {
				return runResult{status: StatusSkipped, message: "single_node_triggered"}
			}
		}
	}

	if trigger == TriggerSchedule {
		if generation, ok := ctx.Value(limitedRunGenerationKey{}).(uint64); ok {
			claimed, err := claimLimitedRun(ctx, task.Code, generation, limitedRunMax(task.Mode, task.Times))
			if err != nil {
				return runResult{status: StatusFailed, message: "领取定时执行次数失败", errText: err.Error()}
			}
			if !claimed {
				return runResult{status: StatusSkipped, message: "limited_runs_exhausted_or_config_changed"}
			}
		}
	}

	executing = true
	updateTaskStatus(ctx, task, StatusRunning, "执行中")
	handlerCtx := ctx
	if lease != nil {
		handlerCtx = lease.Context()
	}
	runCtx, cancel := context.WithTimeout(handlerCtx, task.MaxRuntime)
	defer cancel()
	// 到期立即告警；不提前释放锁或并发名额。
	stopWarning := context.AfterFunc(runCtx, func() {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			g.Log().Warningf(context.WithoutCancel(ctx), "schedule task %s exceeded max runtime %s; waiting for handler exit", task.Code, task.MaxRuntime)
		}
	})
	defer stopWarning()
	if err := runCtx.Err(); err != nil {
		return runResult{status: StatusFailed, message: "任务执行前已取消", errText: err.Error()}
	}
	err := task.Handler(runCtx)
	if lease != nil && lease.RenewError() != nil {
		return runResult{status: StatusFailed, message: "执行期间失去分布式锁，需核实业务结果", errText: lease.RenewError().Error()}
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return runResult{status: StatusTimeout, message: "执行超时", errText: runCtx.Err().Error()}
	}
	if err != nil {
		return runResult{status: StatusFailed, message: "执行失败", errText: err.Error()}
	}
	if err := runCtx.Err(); err != nil {
		return runResult{status: StatusFailed, message: "执行已取消", errText: err.Error()}
	}
	return result
}

func (s *Scheduler) recordResult(ctx context.Context, task Task, trigger string, started time.Time, result runResult) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	recordLog(ctx, task, trigger, started, result)
	if result.status != StatusSkipped {
		updateTaskStatus(ctx, task, result.status, firstNonEmpty(result.errText, result.message))
	}
}

func (s *Scheduler) acquireSlot(ctx context.Context, task Task) bool {
	if ctx.Err() != nil {
		return false
	}
	if s.config.WhenBusy != WhenBusyWait {
		return s.tryAcquireSlot(task)
	}
	waitCtx, cancel := context.WithTimeout(ctx, s.config.BusyWaitTimeout)
	defer cancel()
	if s.normalSem != nil && !task.Critical {
		select {
		case s.normalSem <- struct{}{}:
		case <-waitCtx.Done():
			return false
		}
	}
	select {
	case s.sem <- struct{}{}:
		if waitCtx.Err() != nil {
			s.releaseSlot(task)
			return false
		}
		return true
	case <-waitCtx.Done():
		if s.normalSem != nil && !task.Critical {
			<-s.normalSem
		}
		return false
	}
}

func (s *Scheduler) tryAcquireSlot(task Task) bool {
	if s.normalSem != nil && !task.Critical {
		select {
		case s.normalSem <- struct{}{}:
		default:
			return false
		}
	}
	select {
	case s.sem <- struct{}{}:
		return true
	default:
		if s.normalSem != nil && !task.Critical {
			<-s.normalSem
		}
		return false
	}
}

func (s *Scheduler) releaseSlot(task Task) {
	<-s.sem
	if s.normalSem != nil && !task.Critical {
		<-s.normalSem
	}
}

func (s *Scheduler) ensureRedisLock(ctx context.Context) error {
	group := g.Cfg().MustGet(ctx, "schedule.redisGroup", "default").String()
	if err := redislock.Ping(ctx, redislock.Group(group)); err != nil {
		return err
	}
	s.SetRedisLockGroup(group)
	return nil
}

func loadRuntimeConfig(ctx context.Context) RuntimeConfig {
	enabled := g.Cfg().MustGet(ctx, "schedule.enabled", true).Bool()
	maxConcurrent := g.Cfg().MustGet(ctx, "schedule.maxConcurrent", 5).Int()
	whenBusy := g.Cfg().MustGet(ctx, "schedule.whenBusy", WhenBusySkip).String()
	if whenBusy != WhenBusyWait {
		whenBusy = WhenBusySkip
	}
	busyWaitTimeout := time.Duration(g.Cfg().MustGet(ctx, "schedule.busyWaitTimeout", 30).Int()) * time.Second
	return RuntimeConfig{
		Enabled:          enabled,
		MaxConcurrent:    maxConcurrent,
		CriticalReserved: g.Cfg().MustGet(ctx, "schedule.criticalReserved", 0).Int(),
		WhenBusy:         whenBusy,
		BusyWaitTimeout:  busyWaitTimeout,
	}
}

func envAllowed(ctx context.Context, envs []string) bool {
	if len(envs) == 0 {
		return true
	}
	value, err := g.Cfg().Get(ctx, "app.env")
	if err != nil || value.IsNil() {
		return false
	}
	current := value.String()
	for _, env := range envs {
		if env == current {
			return true
		}
	}
	return false
}

func inRunWindow(window *RunWindow) bool {
	return inRunWindowAt(window, gtime.Now().Format("H:i"))
}

func inRunWindowAt(window *RunWindow, now string) bool {
	if window == nil {
		return true
	}
	if err := ValidateRunWindow(window.Start, window.End); err != nil {
		return false
	}
	if window.Start != "" && window.End != "" && window.Start > window.End {
		return now >= window.Start || now <= window.End
	}
	return (window.Start == "" || now >= window.Start) && (window.End == "" || now <= window.End)
}

// ValidateRunWindow 允许空边界，非空值必须使用完整的 24 小时制 HH:mm。
func ValidateRunWindow(start, end string) error {
	for _, value := range []string{start, end} {
		if value == "" {
			continue
		}
		if _, err := time.Parse("15:04", value); err != nil || len(value) != 5 {
			return fmt.Errorf("运行时间窗口必须使用 HH:mm 格式: %q", value)
		}
	}
	return nil
}
