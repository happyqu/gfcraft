package engine

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/happyqu/gfcraft/internal/dao"
)

const requestTable = "sys_schedule_request"

const (
	requestHeartbeatInterval = 15 * time.Second
	requestHeartbeatTimeout  = 2 * time.Minute
	requestStatusInterrupted = "interrupted"
	requestStatusExpired     = "expired"
)

// RequestRun persists intent only. Repeated submissions of an active task
// return the existing request ID; a completed request can be submitted again.
func RequestRun(ctx context.Context, code string) (int64, error) {
	return Default().requestRun(ctx, code)
}

func (s *Scheduler) requestRun(ctx context.Context, code string) (int64, error) {
	if err := s.CheckTaskModule(code); err != nil {
		return 0, err
	}
	if _, ok := s.Task(code); !ok {
		return 0, fmt.Errorf("计划任务不存在: %s", code)
	}
	timeout := requestPendingTimeout(ctx)
	var requestID int64
	// 同一任务的提交在唯一 code 对应的任务行上串行化，不锁整张请求表。
	// READ COMMITTED 避免无关任务之间不必要的间隙锁；若外层已有事务则沿用其提交边界。
	err := dao.SysScheduleTask.DB().TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationNested,
		Isolation:   sql.LevelReadCommitted,
	}, func(ctx context.Context, tx gdb.TX) error {
		taskID, err := tx.Model(dao.SysScheduleTask.Table()).Where("code", code).LockUpdate().Value("id")
		if err != nil {
			return err
		}
		if taskID == nil {
			return fmt.Errorf("计划任务不存在: %s", code)
		}
		model := tx.Model(requestTable).Safe()
		// 即使执行器未启动，重新提交时也不能复用已经过期的 pending。
		if err := expirePendingOn(model.Where("task_code", code), timeout); err != nil {
			return err
		}
		active, err := model.Where("task_code", code).
			WhereIn("status", []string{"pending", StatusRunning}).
			OrderDesc("id").LockUpdate().Value("id")
		if err != nil {
			return err
		}
		if active != nil {
			requestID = active.Int64()
			return nil
		}
		requestID, err = model.Data(g.Map{
			"task_code": code, "status": "pending",
			"created_at": gdb.Raw("CURRENT_TIMESTAMP"),
		}).InsertAndGetId()
		return err
	})
	if err != nil {
		return 0, err
	}
	return requestID, nil
}

// RequestStatus is a persisted manual request, independent of task/worker status.
type RequestStatus struct {
	ID          int64       `json:"id" orm:"id"`
	TaskCode    string      `json:"taskCode" orm:"task_code"`
	Status      string      `json:"status" orm:"status"`
	Message     string      `json:"message" orm:"message"`
	CreatedAt   *gtime.Time `json:"createdAt" orm:"created_at"`
	StartedAt   *gtime.Time `json:"startedAt" orm:"started_at"`
	FinishedAt  *gtime.Time `json:"finishedAt" orm:"finished_at"`
	HeartbeatAt *gtime.Time `json:"heartbeatAt" orm:"heartbeat_at"`
}

func GetRequest(ctx context.Context, id int64) (*RequestStatus, error) {
	var request *RequestStatus
	if err := dao.SysScheduleRequest.Ctx(ctx).Where("id", id).Scan(&request); err != nil {
		return nil, err
	}
	if request == nil {
		return nil, fmt.Errorf("执行请求不存在: %d", id)
	}
	return request, nil
}

// LatestRequests loads one request per task in a single query for the task grid.
func LatestRequests(ctx context.Context, codes []string) (map[string]RequestStatus, error) {
	result := make(map[string]RequestStatus)
	if len(codes) == 0 {
		return result, nil
	}
	ids := dao.SysScheduleRequest.Ctx(ctx).Fields("MAX(id)").WhereIn("task_code", codes).Group("task_code")
	var requests []RequestStatus
	if err := dao.SysScheduleRequest.Ctx(ctx).WhereIn("id", ids).Scan(&requests); err != nil {
		return nil, err
	}
	for _, request := range requests {
		result[request.TaskCode] = request
	}
	return result, nil
}

type runRequest struct {
	ID       uint64 `orm:"id"`
	TaskCode string `orm:"task_code"`
}

// claimRequest uses an atomic compare-and-set, including across worker processes.
// Running requests are never automatically replayed after a crash: handlers may
// have committed business side effects before the worker lost its connection.
func claimRequest(ctx context.Context, id uint64, timeout int) (bool, error) {
	return claimRequestOn(backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable), id, timeout)
}

func claimRequestOn(model *gdb.Model, id uint64, timeout int) (bool, error) {
	result, err := model.
		Where("id", id).Where("status", "pending").
		Where(pendingAgePredicate(">=", timeout)).
		Data(g.Map{"status": "running", "started_at": gdb.Raw("CURRENT_TIMESTAMP"), "heartbeat_at": gdb.Raw("CURRENT_TIMESTAMP")}).Update()
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func finishRequest(ctx context.Context, id uint64, result runResult) {
	_, err := backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable).Where("id", id).
		WhereIn("status", []string{StatusRunning, requestStatusInterrupted}).Data(g.Map{
		"status": result.status, "message": trimMessage(firstNonEmpty(result.errText, result.message), 500),
		"finished_at": gdb.Raw("CURRENT_TIMESTAMP"),
	}).Update()
	if err != nil {
		g.Log().Errorf(ctx, "finish schedule request %d: %v", id, err)
	}
}

// 心跳中断只说明业务结果未知，不重新入队。
func interruptStaleRequests(ctx context.Context, codes []string) error {
	if len(codes) == 0 {
		return nil
	}
	model := backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable)
	stale := model.Where("status", StatusRunning).
		Where(fmt.Sprintf("heartbeat_at < DATE_SUB(CURRENT_TIMESTAMP, INTERVAL %d SECOND)", int(requestHeartbeatTimeout.Seconds())))
	ids, err := stale.
		WhereIn("task_code", codes).Fields("id").
		OrderAsc("heartbeat_at").Limit(requestMaintenanceBatch).Array()
	if err != nil || len(ids) == 0 {
		return err
	}
	_, err = stale.WhereIn("id", ids).
		Data(g.Map{
			"status":      requestStatusInterrupted,
			"message":     "执行器心跳中断，结果未知，请核实业务记录后再决定是否重新执行",
			"finished_at": gdb.Raw("CURRENT_TIMESTAMP"),
		}).Update()
	return err
}

// 心跳独立于任务超时；处理器尚未返回时仍应保留执行中的状态。
func startRequestHeartbeat(ctx context.Context, id uint64) func() {
	heartbeatCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(requestHeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				writeCtx, stop := context.WithTimeout(heartbeatCtx, 5*time.Second)
				_, err := backgroundModel(writeCtx, dao.SysScheduleRequest.DB(), requestTable).
					Where("id", id).Where("status", StatusRunning).
					Data(g.Map{"heartbeat_at": gdb.Raw("CURRENT_TIMESTAMP")}).Update()
				stop()
				if err != nil && heartbeatCtx.Err() == nil {
					g.Log().Warningf(ctx, "refresh schedule request heartbeat %d: %v", id, err)
				}
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

func (s *Scheduler) requestCodes() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	codes := make([]string, 0, len(s.tasks))
	for _, task := range s.tasks {
		codes = append(codes, task.Code)
	}
	return codes
}

func (s *Scheduler) requestGroups() [][]string {
	if s.config.CriticalReserved == 0 {
		return [][]string{s.requestCodes()}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var criticalCodes, normalCodes []string
	for _, task := range s.tasks {
		if task.Critical {
			criticalCodes = append(criticalCodes, task.Code)
		} else {
			normalCodes = append(normalCodes, task.Code)
		}
	}
	groups := [][]string{criticalCodes, normalCodes}
	if s.normalFirst {
		groups[0], groups[1] = groups[1], groups[0]
	}
	s.normalFirst = !s.normalFirst
	return groups
}

func (s *Scheduler) consumeRequests(ctx context.Context) error {
	if len(s.sem) == cap(s.sem) {
		return nil
	}
	timeout := requestPendingTimeout(ctx)
	var requests []runRequest
	for _, group := range s.requestGroups() {
		if len(group) == 0 {
			continue
		}
		var batch []runRequest
		if err := backgroundModel(ctx, dao.SysScheduleRequest.DB(), requestTable).Where("status", "pending").
			WhereIn("task_code", group).Where(pendingAgePredicate(">=", timeout)).OrderAsc("id").Limit(s.config.MaxConcurrent).Scan(&batch); err != nil {
			return err
		}
		requests = append(requests, batch...)
	}
	if len(requests) == 0 {
		return nil
	}
	codes := make([]string, 0, len(requests))
	for _, request := range requests {
		codes = append(codes, request.TaskCode)
	}
	// Read from the primary after selecting requests so settings committed
	// before submission are visible even when the scheduler snapshot is older.
	configs, err := loadTaskConfigs(backgroundModel(ctx, dao.SysScheduleTask.DB(), dao.SysScheduleTask.Table()).
		Master().WhereIn("code", codes))
	if err != nil {
		return err
	}
	for _, request := range requests {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Reserve capacity before claiming. A busy executor leaves work pending.
		base, _ := s.Task(request.TaskCode)
		if !s.tryAcquireSlot(base) {
			continue
		}
		if !s.beginWork() {
			s.releaseSlot(base)
			return nil
		}
		claimed, err := claimRequest(ctx, request.ID, timeout)
		if err != nil || !claimed {
			s.releaseSlot(base)
			s.work.Done()
			if err != nil {
				return err
			}
			continue
		}
		cfg, exists := configs[request.TaskCode]
		// 领取成功后的任务独立于本轮轮询的取消信号，保留原始业务上下文值。
		// 降噪只作用于每条后台 SQL，不会通过上下文传播到处理器。
		runCtx := context.WithoutCancel(ctx)
		go func(request runRequest) {
			defer s.work.Done()
			defer s.releaseSlot(base)
			stopHeartbeat := startRequestHeartbeat(runCtx, request.ID)
			defer stopHeartbeat()
			result := s.executeRequest(runCtx, base, cfg, exists)
			stopHeartbeat()
			finishCtx, cancel := context.WithTimeout(runCtx, 10*time.Second)
			defer cancel()
			finishRequest(finishCtx, request.ID, result)
		}(request)
	}
	return nil
}

// The caller owns admission and a concurrency slot before claiming a request.
// runCtx 独立于轮询的取消信号，任务处理器与执行日志使用正常业务数据库。
func (s *Scheduler) executeRequest(runCtx context.Context, base Task, cfg taskConfig, exists bool) runResult {
	// 停用模块保留任务定义，已入队的请求标记为跳过，不留到下次启用重放。
	if base.ModuleDisabled {
		return runResult{status: StatusSkipped, message: errTaskModuleDisabled.Error()}
	}
	result := runResult{status: StatusFailed, message: "任务配置不存在"}
	if !exists {
		s.recordResult(runCtx, base, TriggerManual, time.Now(), result)
		return result
	}
	if _, err := validateConfig(cfg); err != nil {
		result.message, result.errText = "任务配置无效", err.Error()
		s.recordResult(runCtx, base, TriggerManual, time.Now(), result)
		return result
	}
	task := applyTaskConfig(base, cfg)
	if result, ok := checkExecution(runCtx, task, TriggerManual); !ok {
		s.recordResult(runCtx, task, TriggerManual, time.Now(), result)
		return result
	}
	return s.run(runCtx, task, TriggerManual, time.Time{})
}
