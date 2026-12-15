package engine

import (
	"context"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/happyqu/gfcraft/internal/database/migration"
	"github.com/happyqu/gfcraft/manifest/migrations"
)

// 在一次性 MySQL 数据库中应用全部系统迁移。
func TestRequestLifecycleMySQL(t *testing.T) {
	link := os.Getenv("GFCRAFT_SCHEDULE_TEST_DSN")
	if link == "" {
		t.Skip("set GFCRAFT_SCHEDULE_TEST_DSN to an empty disposable MySQL database")
	}
	adapter, err := gcfg.NewAdapterContent("app:\n  env: prod\nschedule:\n  enabled: true\n")
	if err != nil {
		t.Fatal(err)
	}
	previous := g.Cfg().GetAdapter()
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	if err := gdb.SetConfig(gdb.Config{"default": {{Link: link}}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if tables, err := g.DB().Tables(ctx); err != nil || len(tables) != 0 {
		t.Fatalf("integration database must be empty: tables=%v err=%v", tables, err)
	}
	db, err := g.DB().Master()
	if err != nil {
		t.Fatal(err)
	}
	all, err := migration.LoadMigrations(migrations.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range all {
		for _, statement := range item.Statements {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Run("concurrent registration preserves stored configuration", func(t *testing.T) {
		definition := normalizeTask(Task{
			Code: "review.register", Enabled: true, Handler: func(context.Context) error { return nil },
		})
		const registrars = 8
		results := make(chan error, registrars)
		start := make(chan struct{})
		for range registrars {
			go func() {
				<-start
				cfg, err := defaultRegisterMissingTask(ctx, definition)
				if err == nil && (cfg.Code != definition.Code || cfg.LimitedRunGeneration != 1) {
					t.Errorf("registration returned %#v", cfg)
				}
				results <- err
			}()
		}
		close(start)
		for range registrars {
			if err := <-results; err != nil {
				t.Error(err)
			}
		}
		table := g.DB().Model("sys_schedule_task").Ctx(ctx).Safe()
		if _, err := table.Where("code", definition.Code).
			Data(g.Map{"enabled": 0, "cron": "0 0 3 * * *", "limited_run_generation": 2, "limited_run_count": 1}).Update(); err != nil {
			t.Fatal(err)
		}
		cfg, err := defaultRegisterMissingTask(ctx, definition)
		if err != nil || cfg.Enabled || cfg.Cron != "0 0 3 * * *" || cfg.LimitedRunGeneration != 2 || cfg.LimitedRunCount != 1 {
			t.Fatalf("stored config = %#v, error = %v", cfg, err)
		}
	})
	t.Run("sync reports soft-deleted task without modifying it", func(t *testing.T) {
		s := NewScheduler()
		defer closeScheduler(t, s)
		task := Task{Code: "review.archived", Remark: "original", Handler: func(context.Context) error { return nil }}
		s.Register(task)
		if err := s.SyncKnownTasks(ctx); err != nil {
			t.Fatal(err)
		}
		task.Remark = "updated before archiving"
		s.Register(task)
		if err := s.SyncKnownTasks(ctx); err != nil {
			t.Fatal(err)
		}
		table := g.DB().Model("sys_schedule_task").Ctx(ctx).Safe().Where("code", task.Code)
		if _, err := table.Delete(); err != nil {
			t.Fatal(err)
		}
		task.Remark = "new metadata"
		s.Register(task)
		if err := s.SyncKnownTasks(ctx); err == nil || !strings.Contains(err.Error(), task.Code) {
			t.Fatalf("sync should report the archived task, got %v", err)
		}
		for _, code := range []string{task.Code, "review.missing"} {
			if err := s.ResetLimitedRun(ctx, code); err == nil || !strings.Contains(err.Error(), code) {
				t.Fatalf("reset should report unavailable task %s, got %v", code, err)
			}
		}
		row, err := table.Unscoped().One()
		if err != nil || len(row) == 0 || row["deleted_at"].IsNil() || row["remark"].String() != "updated before archiving" {
			t.Fatalf("archived row does not have the last active metadata: %v, err=%v", row, err)
		}
	})
	t.Run("manual request uses settings saved after refresh", func(t *testing.T) {
		s := NewScheduler()
		defer closeScheduler(t, s)
		var runs atomic.Int32
		task := Task{Code: "review.fresh-config", Enabled: true, Envs: []string{"prod"}, Handler: func(context.Context) error {
			runs.Add(1)
			return nil
		}}
		s.Register(task)
		if err := s.refresh(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := g.DB().Model("sys_schedule_task").Ctx(ctx).Where("code", task.Code).
			Data(g.Map{"envs": "staging"}).Update(); err != nil {
			t.Fatal(err)
		}
		id, err := s.requestRun(ctx, task.Code)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.consumeRequests(ctx); err != nil {
			t.Fatal(err)
		}
		s.work.Wait()
		request, err := GetRequest(ctx, id)
		if err != nil || request.Status != StatusSkipped || request.Message != "env_mismatch" || runs.Load() != 0 {
			t.Fatalf("request = %+v, runs = %d, err = %v", request, runs.Load(), err)
		}
	})
	s := NewScheduler()
	defer closeScheduler(t, s)
	var runs atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	task := normalizeTask(Task{Code: "review.success", Handler: func(context.Context) error {
		runs.Add(1)
		close(started)
		<-release
		return nil
	}})
	invalid := task
	invalid.Code = "review.invalid"
	s.Register(task)
	s.Register(invalid)
	s.SetRuntimeConfig(RuntimeConfig{MaxConcurrent: 1})
	if err := s.SyncKnownTasks(ctx); err != nil {
		t.Fatal(err)
	}
	// Several HTTP processes can submit the same task concurrently.
	const submitters = 12
	ids := make(chan int64, submitters)
	errs := make(chan error, submitters)
	var submissions sync.WaitGroup
	for range submitters {
		submissions.Add(1)
		go func() {
			defer submissions.Done()
			id, err := s.requestRun(ctx, task.Code)
			ids <- id
			errs <- err
		}()
	}
	submissions.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var firstID int64
	for id := range ids {
		if firstID == 0 {
			firstID = id
		}
		if id <= 0 || id != firstID {
			t.Fatalf("duplicate submission created another request: %d / %d", id, firstID)
		}
	}
	pending, err := GetRequest(ctx, firstID)
	if err != nil || pending.Status != "pending" || pending.CreatedAt == nil || pending.StartedAt != nil {
		t.Fatalf("pending=%+v err=%v", pending, err)
	}
	if err := s.consumeRequests(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("worker did not execute request")
	}
	running, err := GetRequest(ctx, firstID)
	if err != nil || running.Status != StatusRunning || running.StartedAt == nil || running.HeartbeatAt == nil {
		t.Fatalf("running=%+v err=%v", running, err)
	}
	if !running.StartedAt.Equal(running.HeartbeatAt) {
		t.Fatalf("request start and initial heartbeat must use the same database clock: %v != %v", running.StartedAt, running.HeartbeatAt)
	}
	if sameID, err := s.requestRun(ctx, task.Code); err != nil || sameID != firstID {
		t.Fatalf("running task submission did not reuse request: %d %v", sameID, err)
	}
	staleID, err := g.DB().Model(requestTable).Ctx(ctx).Data(g.Map{
		"task_code": task.Code, "status": StatusRunning,
		"created_at":   gdb.Raw("CURRENT_TIMESTAMP"),
		"started_at":   gdb.Raw("CURRENT_TIMESTAMP"),
		"heartbeat_at": gdb.Raw("DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 3 MINUTE)"),
	}).InsertAndGetId()
	if err != nil {
		t.Fatal(err)
	}
	if err := interruptStaleRequests(ctx, []string{task.Code}); err != nil {
		t.Fatal(err)
	}
	stale, err := GetRequest(ctx, staleID)
	if err != nil || stale.Status != requestStatusInterrupted {
		t.Fatalf("stale request=%+v err=%v", stale, err)
	}
	claimed, err := claimRequest(ctx, uint64(staleID), requestPendingTimeout(ctx))
	if err != nil || claimed {
		t.Fatalf("interrupted request was replayed: claimed=%v err=%v", claimed, err)
	}
	active, err := GetRequest(ctx, firstID)
	if err != nil || active.Status != StatusRunning {
		t.Fatalf("active request=%+v err=%v", active, err)
	}
	finishRequest(ctx, uint64(staleID), runResult{status: StatusSuccess})
	stale, err = GetRequest(ctx, staleID)
	if err != nil || stale.Status != StatusSuccess {
		t.Fatalf("recovered request=%+v err=%v", stale, err)
	}
	var age int
	if err := db.QueryRowContext(ctx, "SELECT ABS(TIMESTAMPDIFF(SECOND, finished_at, CURRENT_TIMESTAMP)) FROM sys_schedule_request WHERE id=?", staleID).Scan(&age); err != nil || age > 15 {
		t.Fatalf("request completion must use the database clock: age=%d, err=%v", age, err)
	}
	if _, err := g.DB().Model(requestTable).Ctx(ctx).Where("id", staleID).Delete(); err != nil {
		t.Fatal(err)
	}
	invalidID, err := s.requestRun(ctx, invalid.Code)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.DB().Model("sys_schedule_task").Ctx(ctx).Where("code", invalid.Code).Data(g.Map{"cron": "invalid"}).Update(); err != nil {
		t.Fatal(err)
	}
	if err := s.consumeRequests(ctx); err != nil {
		t.Fatal(err)
	}
	stillPending, err := GetRequest(ctx, invalidID)
	if err != nil || stillPending.Status != "pending" {
		t.Fatalf("busy request=%+v err=%v", stillPending, err)
	}
	close(release)
	waitStatus := func(id int64, status string) {
		t.Helper()
		for ctx.Err() == nil {
			// Simulate subsequent worker polls: a completed request may be persisted
			// just before its goroutine releases the concurrency slot.
			if err := s.consumeRequests(ctx); err != nil {
				t.Fatal(err)
			}
			request, err := GetRequest(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if request.Status == status {
				if request.FinishedAt == nil {
					t.Fatal("finished request has no timestamp")
				}
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("request %d never reached %s", id, status)
	}
	waitStatus(firstID, StatusSuccess)
	if err := s.consumeRequests(ctx); err != nil {
		t.Fatal(err)
	}
	waitStatus(invalidID, StatusFailed)
	latest, err := LatestRequests(ctx, []string{task.Code, invalid.Code, "unknown"})
	if err != nil || len(latest) != 2 || latest[task.Code].ID != firstID || latest[invalid.Code].ID != invalidID || latest[invalid.Code].Message == "" {
		t.Fatalf("latest=%+v err=%v", latest, err)
	}
	newID, err := s.requestRun(ctx, task.Code)
	if err != nil {
		t.Fatal(err)
	}
	latest, err = LatestRequests(ctx, []string{task.Code, invalid.Code})
	if err != nil || latest[task.Code].ID != newID || latest[task.Code].Status != "pending" || latest[invalid.Code].ID != invalidID {
		t.Fatalf("latest query did not isolate each task's newest request: %+v err=%v", latest, err)
	}
	stoppedTask := task
	stoppedTask.ModuleDisabled = true
	s.Register(stoppedTask)
	waitStatus(newID, StatusSkipped)
	history, err := GetRequest(ctx, firstID)
	if err != nil || history.Status != StatusSuccess {
		t.Fatalf("history changed: %+v err=%v", history, err)
	}
	if _, err := GetRequest(ctx, invalidID+100); err == nil {
		t.Fatal("missing request accepted")
	}
	if _, err := s.requestRun(ctx, "unknown"); err == nil {
		t.Fatal("unknown task accepted")
	}
	logs, err := g.DB().Model("sys_schedule_log").Ctx(ctx).Where("task_code", invalid.Code).Where("status", StatusFailed).Count()
	if err != nil || logs != 1 || runs.Load() != 1 {
		t.Fatalf("logs=%d runs=%d err=%v", logs, runs.Load(), err)
	}
	t.Run("pending expiry and history retention", func(t *testing.T) {
		model := g.DB().Model(requestTable).Ctx(ctx).Safe()
		makeRequest := func(status, age string) int64 {
			t.Helper()
			id, err := model.Data(g.Map{
				"task_code": invalid.Code, "status": status,
				"created_at": gdb.Raw(age), "finished_at": gdb.Raw(age),
			}).InsertAndGetId()
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
		oldPending := makeRequest("pending", "DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 31 MINUTE)")
		if claimed, err := claimRequest(ctx, uint64(oldPending), requestPendingTimeout(ctx)); err != nil || claimed {
			t.Fatalf("expired request was claimed: %v %v", claimed, err)
		}
		replacement, err := s.requestRun(ctx, invalid.Code)
		if err != nil || replacement == oldPending {
			t.Fatalf("expired submission reused: %d %v", replacement, err)
		}
		if expired, err := GetRequest(ctx, oldPending); err != nil || expired.Status != requestStatusExpired {
			t.Fatalf("expired request: %+v %v", expired, err)
		}
		otherExpired := makeRequest("pending", "DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 31 MINUTE)")
		if err := expirePendingRequests(ctx, defaultRequestPendingTimeout); err != nil {
			t.Fatal(err)
		}
		if expired, err := GetRequest(ctx, otherExpired); err != nil || expired.Status != requestStatusExpired {
			t.Fatalf("poll did not expire pending request: %+v %v", expired, err)
		}
		old := "DATE_SUB(CURRENT_TIMESTAMP, INTERVAL 31 DAY)"
		oldSuccess := makeRequest(StatusSuccess, old)
		unknown := makeRequest(requestStatusInterrupted, old)
		running := makeRequest(StatusRunning, old)
		if err := purgeRequestHistory(ctx, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := GetRequest(ctx, oldSuccess); err != nil {
			t.Fatal("disabled retention deleted a request")
		}
		if err := purgeRequestHistory(ctx, 30); err != nil {
			t.Fatal(err)
		}
		if n, err := model.Unscoped().Where("id", oldSuccess).Count(); err != nil || n != 0 {
			t.Fatalf("old request not physically removed: %d %v", n, err)
		}
		for _, id := range []int64{replacement, unknown, running, oldPending, firstID} {
			if _, err := GetRequest(ctx, id); err != nil {
				t.Fatalf("retention removed active, unknown or recent request %d: %v", id, err)
			}
		}
	})
	t.Run("durable limited run budget", func(t *testing.T) {
		table := g.DB().Model("sys_schedule_task").Ctx(ctx)
		if _, err := table.Clone().Where("code", invalid.Code).
			Data(g.Map{"mode": ModeTimes, "times": 2, "enabled": 1}).Update(); err != nil {
			t.Fatal(err)
		}
		configs, err := s.LoadTaskConfigs(ctx)
		if err != nil {
			t.Fatal(err)
		}
		cfg := configs[invalid.Code]
		if cfg.LimitedRunGeneration == 0 || cfg.LimitedRunCount != 0 {
			t.Fatalf("initial budget: %+v", cfg)
		}
		var wg sync.WaitGroup
		var winners, failures atomic.Int32
		for range 12 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := claimLimitedRun(ctx, cfg.Code, cfg.LimitedRunGeneration, 2)
				if err != nil {
					failures.Add(1)
				}
				if ok {
					winners.Add(1)
				}
			}()
		}
		wg.Wait()
		if winners.Load() != 2 || failures.Load() != 0 {
			t.Fatalf("winners=%d failures=%d", winners.Load(), failures.Load())
		}
		restarted := NewScheduler()
		defer closeScheduler(t, restarted)
		loaded, err := restarted.LoadTaskConfigs(ctx)
		if err != nil || !limitedRunsExhausted(loaded[cfg.Code]) {
			t.Fatalf("restart lost budget: %+v %v", loaded[cfg.Code], err)
		}
		if _, err := table.Clone().Where("code", cfg.Code).Data(g.Map{"remark": "description only"}).Update(); err != nil {
			t.Fatal(err)
		}
		loaded, err = restarted.LoadTaskConfigs(ctx)
		if err != nil || loaded[cfg.Code].LimitedRunGeneration != cfg.LimitedRunGeneration || loaded[cfg.Code].LimitedRunCount != 2 {
			t.Fatalf("metadata reset budget: %+v %v", loaded[cfg.Code], err)
		}
		if _, err := table.Clone().Where("code", cfg.Code).Data(g.Map{"mode": ModeOnce}).Update(); err != nil {
			t.Fatal(err)
		}
		// Configuration writes reset the generation explicitly, not via a DB trigger.
		if err := restarted.ResetLimitedRun(ctx, cfg.Code); err != nil {
			t.Fatal(err)
		}
		loaded, err = restarted.LoadTaskConfigs(ctx)
		next := loaded[cfg.Code]
		if err != nil || next.LimitedRunGeneration <= cfg.LimitedRunGeneration || next.LimitedRunCount != 0 {
			t.Fatalf("configuration did not reset budget: %+v %v", next, err)
		}
		if ok, err := claimLimitedRun(ctx, cfg.Code, cfg.LimitedRunGeneration, 2); ok || err != nil {
			t.Fatalf("stale callback claimed: %v %v", ok, err)
		}
		if ok, err := claimLimitedRun(ctx, next.Code, next.LimitedRunGeneration, 1); !ok || err != nil {
			t.Fatalf("new generation claim: %v %v", ok, err)
		}
	})
}
