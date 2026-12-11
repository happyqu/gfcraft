package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/internal/dao"
)

// beginWork and Shutdown share the admission lock: no Add may race with Wait.
func (s *Scheduler) beginWork() bool {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.stopping {
		return false
	}
	s.work.Add(1)
	return true
}

// Shutdown stops only this executor, then waits for polling and actual handlers.
// A Scheduler is a single-use process component; create a new one to restart.
func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.stopOnce.Do(func() {
		s.lifecycle.Lock()
		s.stopping = true
		if s.pollCancel != nil {
			s.pollCancel()
		}
		s.lifecycle.Unlock()
		go func() {
			s.work.Wait()
			s.refreshMu.Lock()
			clear(s.scheduled)
			s.refreshMu.Unlock()
			close(s.stopDone)
		}()
	})
	select {
	case <-s.stopDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Scheduler) IsScheduled(code string) bool {
	return s.scheduledEntry(code) != nil
}

func (s *Scheduler) scheduledEntry(code string) *scheduledTask {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	return s.scheduled[code]
}

func (s *Scheduler) poll(ctx context.Context) {
	defer s.work.Done()
	// 轮询上下文本身不绑定数据库，定时器注册与任务处理器不会继承后台 Logger。
	seconds := g.Cfg().MustGet(ctx, "schedule.pollInterval", 3).Int()
	if seconds < 1 {
		seconds = 3
	}
	ticker := time.NewTicker(time.Duration(seconds) * time.Second)
	defer ticker.Stop()
	cleanup := time.NewTicker(time.Minute)
	defer cleanup.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			cleanupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := errors.Join(
				expirePendingRequests(cleanupCtx, requestPendingTimeout(ctx)),
				interruptStaleRequests(cleanupCtx, s.requestCodes()),
				purgeRequestHistory(cleanupCtx, requestRetentionDays(ctx)),
			)
			cancel()
			if err != nil && ctx.Err() == nil {
				g.Log().Warningf(ctx, "schedule request cleanup failed: %v", err)
			}
		case <-ticker.C:
			if err := s.refresh(ctx); err != nil {
				if ctx.Err() == nil {
					g.Log().Errorf(ctx, "schedule refresh failed: %v", err)
				}
				continue
			}
			if err := s.consumeRequests(ctx); err != nil && ctx.Err() == nil {
				g.Log().Errorf(ctx, "schedule request polling failed: %v", err)
			}
		}
	}
}

func (s *Scheduler) refresh(ctx context.Context) error {
	configs, err := loadTaskConfigs(backgroundModel(ctx, dao.SysScheduleTask.DB(), dao.SysScheduleTask.Table()))
	if err != nil {
		return err
	}
	if err := s.reconcile(ctx, configs); err != nil && ctx.Err() == nil {
		g.Log().Errorf(ctx, "schedule configuration reload failed: %v", err)
	}
	return nil
}

func (s *Scheduler) reconcile(ctx context.Context, configs map[string]taskConfig) error {
	var refreshErr error
	tasks := s.taskSnapshot()
	for _, task := range tasks {
		if _, exists := configs[task.Code]; exists || task.ModuleDisabled {
			continue
		}
		registered, err := registerMissingTask(ctx, task)
		if err != nil {
			refreshErr = errors.Join(refreshErr, fmt.Errorf("register schedule config %s: %w", task.Code, err))
			continue
		}
		configs[task.Code] = registered
	}
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	for _, task := range tasks {
		cfg, ok := configs[task.Code]
		if !ok || task.ModuleDisabled {
			delete(s.scheduled, task.Code)
			delete(s.applied, task.Code)
			continue
		}
		if limitedRunsExhausted(cfg) {
			delete(s.scheduled, task.Code)
			s.applied[task.Code] = cfg
			continue
		}
		if previous, ok := s.applied[task.Code]; ok && sameExecutionConfig(previous, cfg) {
			if entry := s.scheduled[task.Code]; entry != nil && previous != cfg {
				entry.task = applyTaskConfig(task, cfg)
			}
			s.applied[task.Code] = cfg
			continue
		}
		if err := s.applyConfig(task, cfg); err != nil {
			// Invalid configuration must not leave an old enabled timer running.
			delete(s.scheduled, task.Code)
			s.applied[task.Code] = cfg
			refreshErr = errors.Join(refreshErr, fmt.Errorf("schedule %s: %w", task.Code, err))
		}
	}
	return refreshErr
}

// Metadata changes must not restart a completed once/times timer.
func sameExecutionConfig(a, b taskConfig) bool {
	a.Name, a.Group, a.Remark = "", "", ""
	b.Name, b.Group, b.Remark = "", "", ""
	// 计数变化不是配置变化，不重建正在运行的定时器。
	a.LimitedRunCount, b.LimitedRunCount = 0, 0
	return a == b
}

func validateConfig(cfg taskConfig) (triggerSchedule, error) {
	if cfg.Mode != ModeNormal && cfg.Mode != ModeOnce && cfg.Mode != ModeTimes {
		return triggerSchedule{}, fmt.Errorf("invalid schedule mode %q", cfg.Mode)
	}
	if cfg.Mode == ModeTimes && cfg.Times <= 0 {
		return triggerSchedule{}, fmt.Errorf("指定次数必须大于 0")
	}
	if cfg.MaxRuntimeSeconds <= 0 {
		return triggerSchedule{}, fmt.Errorf("最长运行时间必须大于 0")
	}
	if err := ValidateRunWindow(cfg.RunWindowStart, cfg.RunWindowEnd); err != nil {
		return triggerSchedule{}, err
	}
	return parseTriggerSchedule(cfg.Cron, cfg.SingleNode)
}

func Validate(cron, mode string, times, maxRuntime int) error {
	_, err := validateConfig(taskConfig{Cron: cron, Mode: mode, Times: times, MaxRuntimeSeconds: maxRuntime})
	return err
}
