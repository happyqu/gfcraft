package engine

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestModuleDisabledRejectsNewManualRequest(t *testing.T) {
	definition := Task{Code: "test.module-disabled", ModuleDisabled: true, Handler: func(context.Context) error { return nil }}
	Register(definition)
	if _, err := RequestRun(context.Background(), definition.Code); !errors.Is(err, errTaskModuleDisabled) {
		t.Fatalf("manual request: %v", err)
	}
}

func TestRequestRunRejectsUnregisteredTask(t *testing.T) {
	if _, err := RequestRun(context.Background(), "test.not-registered"); err == nil {
		t.Fatal("unregistered task request accepted")
	}
}

// Execute production ORM SQL construction without allowing network access.
// The update hook models the database's atomic status predicate.
type requestTestDriver struct{ *mysql.Driver }

func (d *requestTestDriver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &requestTestDriver{&mysql.Driver{Core: core}}, nil
}
func (d *requestTestDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(requestTestConnector{}), nil
}

type requestTestConnector struct{}

func (requestTestConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("test must not connect to a database")
}
func (requestTestConnector) Driver() driver.Driver { return requestSQLDriver{} }

type requestSQLDriver struct{}

func (requestSQLDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("test must not connect to a database")
}
func (d *requestTestDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	return map[string]*gdb.TableField{
		"id":           {Name: "id", Type: "bigint", Key: "PRI"},
		"status":       {Name: "status", Type: "varchar"},
		"created_at":   {Name: "created_at", Type: "datetime"},
		"started_at":   {Name: "started_at", Type: "datetime"},
		"heartbeat_at": {Name: "heartbeat_at", Type: "datetime"},
	}, nil
}

var requestDriverOnce sync.Once

func requestTestModel(t *testing.T, hook gdb.HookFuncUpdate) *gdb.Model {
	t.Helper()
	requestDriverOnce.Do(func() {
		if err := gdb.Register("schedule_claim_test", &requestTestDriver{&mysql.Driver{}}); err != nil {
			panic(err)
		}
	})
	db, err := gdb.New(gdb.ConfigNode{Type: "schedule_claim_test", Name: "schedule_claim_test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	return db.Model(requestTable).Safe().Hook(gdb.HookHandler{Update: hook})
}

func TestConcurrentRequestClaimsUseAtomicPendingPredicate(t *testing.T) {
	var pending atomic.Bool
	pending.Store(true)
	var malformed atomic.Bool
	model := requestTestModel(t, func(ctx context.Context, in *gdb.HookUpdateInput) (sql.Result, error) {
		condition := strings.ReplaceAll(in.Condition, " ", "")
		if !strings.Contains(condition, "`id`=?") || !strings.Contains(condition, "`status`=?") ||
			!strings.Contains(condition, "created_at>=DATE_SUB(CURRENT_TIMESTAMP,INTERVAL1800SECOND)") {
			malformed.Store(true)
		}
		// The pending condition must be a bound WHERE argument, not a SET value.
		if len(in.Args) < 2 || in.Args[len(in.Args)-1] != "pending" {
			malformed.Store(true)
		}
		if pending.CompareAndSwap(true, false) {
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	})
	var winners atomic.Int32
	var failures atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claimed, err := claimRequestOn(model.Clone(), 42, defaultRequestPendingTimeout)
			if err != nil {
				failures.Add(1)
			}
			if claimed {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	if failures.Load() != 0 || winners.Load() != 1 || malformed.Load() {
		t.Fatalf("winners=%d failures=%d malformed SQL=%v", winners.Load(), failures.Load(), malformed.Load())
	}
}

func TestRequestClaimPropagatesDatabaseErrors(t *testing.T) {
	want := errors.New("database unavailable")
	model := requestTestModel(t, func(context.Context, *gdb.HookUpdateInput) (sql.Result, error) { return nil, want })
	claimed, err := claimRequestOn(model, 7, defaultRequestPendingTimeout)
	if claimed || !errors.Is(err, want) {
		t.Fatalf("claimed=%v err=%v", claimed, err)
	}
}
