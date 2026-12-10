package engine

import (
	"context"
	"os"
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

// 此用例只需要系统基线表。
func TestRequestLifecycleMySQL(t *testing.T) {
	link := os.Getenv("GOADMIN_SCHEDULE_TEST_DSN")
	if link == "" {
		t.Skip("set GOADMIN_SCHEDULE_TEST_DSN to an empty disposable MySQL database")
	}
	adapter, err := gcfg.NewAdapterContent("schedule:\n  enabled: true\n")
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
		if item.Version != "000001" {
			continue
		}
		for _, statement := range item.Statements {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	s := NewScheduler()
	s.cron.Stop()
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
	firstID, err := RequestRun(ctx, task.Code)
	if err != nil || firstID <= 0 {
		t.Fatalf("request id=%d err=%v", firstID, err)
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
	claimed, err := claimRequest(ctx, uint64(staleID))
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
	if _, err := g.DB().Model(requestTable).Ctx(ctx).Where("id", staleID).Delete(); err != nil {
		t.Fatal(err)
	}
	invalidID, err := RequestRun(ctx, invalid.Code)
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
	newID, err := RequestRun(ctx, task.Code)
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
	if _, err := RequestRun(ctx, "unknown"); err == nil {
		t.Fatal("unknown task accepted")
	}
	logs, err := g.DB().Model("sys_schedule_log").Ctx(ctx).Where("task_code", invalid.Code).Where("status", StatusFailed).Count()
	if err != nil || logs != 1 || runs.Load() != 1 {
		t.Fatalf("logs=%d runs=%d err=%v", logs, runs.Load(), err)
	}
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
