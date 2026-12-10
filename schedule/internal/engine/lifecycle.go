package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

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
		s.cron.Stop()
		go func() {
			s.work.Wait()
			s.refreshMu.Lock()
			for _, entry := range s.cron.Entries() {
				s.cron.Remove(entry.Name)
			}
			clear(s.scheduled)
			s.cron.Close()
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

func (s *Scheduler) scheduledEntry(code string) *gcron.Entry {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	entry := s.scheduled[code]
	// 单次或指定次数任务执行完后，gcron 会自行移除注册。
	if entry != nil && s.cron.Search(entry.Name) == entry {
		return entry
	}
	return nil
}

// removeScheduled 在 refreshMu 保护下移除该任务当前的注册。
func (s *Scheduler) removeScheduled(code string) {
	if entry := s.scheduled[code]; entry != nil {
		entry.Close()
		delete(s.scheduled, code)
	}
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
			err := purgeRequestHistory(cleanupCtx, requestRetentionDays(ctx))
			cancel()
			if err != nil && ctx.Err() == nil {
				g.Log().Warningf(ctx, "schedule request history cleanup failed: %v", err)
			}
		case <-ticker.C:
			if err := s.refresh(ctx); err != nil {
				g.Log().Errorf(ctx, "schedule refresh failed: %v", err)
			}
			if err := s.consumeRequests(ctx); err != nil && ctx.Err() == nil {
				g.Log().Errorf(ctx, "schedule request polling failed: %v", err)
			}
		}
	}
}

func (s *Scheduler) refresh(ctx context.Context) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	configs, err := loadTaskConfigs(backgroundModel(ctx, dao.SysScheduleTask.DB(), dao.SysScheduleTask.Table()))
	if err != nil {
		return err
	}
	return s.reconcile(ctx, configs)
}

// reconcile runs under refreshMu; unchanged configuration keeps once/times
// counters intact instead of recreating timers on every poll.
func (s *Scheduler) reconcile(ctx context.Context, configs map[string]taskConfig) error {
	var refreshErr error
	for _, task := range s.Tasks() {
		if task.ModuleDisabled {
			s.removeScheduled(task.Code)
			delete(s.applied, task.Code)
			continue
		}
		cfg, ok := configs[task.Code]
		if !ok {
			// 代码中已注册但数据库尚无记录：按代码里的默认配置补登记，
			// 避免新项目必须先手动执行 schedule:sync 才能消除告警。
			registered, err := registerMissingTask(ctx, task)
			if err != nil {
				s.removeScheduled(task.Code)
				delete(s.applied, task.Code)
				refreshErr = errors.Join(refreshErr, fmt.Errorf("register schedule config %s: %w", task.Code, err))
				continue
			}
			cfg = registered
			configs[task.Code] = registered
		}
		if limitedRunsExhausted(cfg) {
			s.removeScheduled(task.Code)
			s.applied[task.Code] = cfg
			continue
		}
		if previous, ok := s.applied[task.Code]; ok && sameExecutionConfig(previous, cfg) {
			s.applied[task.Code] = cfg
			continue
		}
		if err := s.applyConfig(ctx, cfg); err != nil {
			// Invalid configuration must not leave an old enabled timer running.
			s.removeScheduled(task.Code)
			delete(s.applied, task.Code)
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

func validateConfig(cfg taskConfig) error {
	if cfg.Mode != ModeNormal && cfg.Mode != ModeOnce && cfg.Mode != ModeTimes {
		return fmt.Errorf("invalid schedule mode %q", cfg.Mode)
	}
	if cfg.Mode == ModeTimes && cfg.Times <= 0 {
		return fmt.Errorf("指定次数必须大于 0")
	}
	if cfg.MaxRuntimeSeconds <= 0 {
		return fmt.Errorf("最长运行时间必须大于 0")
	}
	if err := ValidateRunWindow(cfg.RunWindowStart, cfg.RunWindowEnd); err != nil {
		return err
	}
	// Use the same parser for distributed execution and administrative validation.
	// This also rejects invalid steps and nonpositive intervals before gcron sees them.
	if _, err := parseTriggerSchedule(cfg.Cron); err != nil {
		return err
	}
	if cfg.SingleNode {
		return nil
	}
	// Every-node timers retain GoFrame scheduling and syntax validation.
	cron := gcron.New()
	cron.Stop()
	defer cron.Close()
	entry, err := cron.Add(context.Background(), cfg.Cron, func(context.Context) {})
	if err != nil {
		return err
	}
	cron.Remove(entry.Name)
	return nil
}

func Validate(cron, mode string, times, maxRuntime int) error {
	return validateConfig(taskConfig{Cron: cron, Mode: mode, Times: times, MaxRuntimeSeconds: maxRuntime})
}
