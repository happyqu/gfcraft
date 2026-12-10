package engine

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	appconfig "github.com/happyqu/gfcraft/config"
)

// 轮询路径必须使用降噪数据库，而任务处理器与状态记录不能继承它：
// 否则业务 SQL 会被一起降噪，debug 打开时反而看不到真正的查询。
func TestBackendContextIsolatesSchedulerQueriesFromHandlers(t *testing.T) {
	// 轮询在后端上下文里附加降噪数据库；先跳过真实 g.DB()，单独验证装配与隔离。
	backendDB, logger := quietTestDB(t)
	s := NewScheduler()
	defer closeScheduler(t, s)
	s.quietDB = backendDB
	s.quietOnce.Do(func() {})

	backendCtx, cancelBackend := s.backendCtx(context.Background())
	defer cancelBackend()
	if gdb.DBFromCtx(backendCtx) != backendDB {
		t.Fatal("polling context lost the quiet database")
	}
	// 抢占与心跳在轮询上下文基础上派生子上下文，必须继续安静。
	if gdb.DBFromCtx(context.WithoutCancel(backendCtx)) != backendDB {
		t.Fatal("claim/heartbeat context lost the quiet database")
	}
	// 处理器上下文来自原始轮询上下文，不携带轮询专用的数据库。
	if gdb.DBFromCtx(context.WithoutCancel(context.Background())) != nil {
		t.Fatal("business context inherited the polling database")
	}
	if backendDB.GetCore().GetLogger() != logger {
		t.Fatal("backend database logger not wired")
	}
}

// quietTestDB 构造不连库的数据库对象，用于验证上下文装配。
func quietTestDB(t *testing.T) (gdb.DB, glog.ILogger) {
	t.Helper()
	const name = "schedule_backend_log"
	if err := gdb.Register(name, &backendLogDriver{&mysql.Driver{}}); err != nil {
		t.Fatal(err)
	}
	db, err := gdb.New(gdb.ConfigNode{Type: name, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })
	logger := appconfig.BackgroundSQLLogger()
	db.GetCore().SetLogger(logger)
	return db, logger
}

type backendLogDriver struct{ *mysql.Driver }

func (d *backendLogDriver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &backendLogDriver{&mysql.Driver{Core: core}}, nil
}

func (d *backendLogDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(backendLogConnector{}), nil
}

type backendLogConnector struct{}

func (backendLogConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("test must not connect to a database")
}
func (backendLogConnector) Driver() driver.Driver { return backendLogSQLDriver{} }

type backendLogSQLDriver struct{}

func (backendLogSQLDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("test must not connect to a database")
}
