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
)

// 生产查询装配必须使用独立 Core；只验证 context.WithValue 不足以覆盖 ORM 实际选用的数据库。
func TestBackgroundModelKeepsBusinessLogger(t *testing.T) {
	db := testBackendDB(t)
	logger := glog.New()
	logger.SetLevel(glog.LEVEL_ALL)
	db.GetCore().SetLogger(logger)
	db.GetCore().SetDebug(true)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	model := backgroundModel(ctx, db, requestTable)
	queryDB := gdb.DBFromCtx(model.GetCtx())
	if queryDB == nil || queryDB.GetCore() == db.GetCore() {
		t.Fatal("background query uses the shared database core")
	}
	quiet, ok := queryDB.GetCore().GetLogger().(*glog.Logger)
	if !ok || quiet == logger || quiet.GetLevel()&glog.LEVEL_DEBU != 0 {
		t.Fatal("background logger still accepts debug SQL")
	}
	if db.GetCore().GetLogger() != logger || logger.GetLevel()&glog.LEVEL_DEBU == 0 ||
		!db.GetCore().GetDebug() || !queryDB.GetCore().GetDebug() {
		t.Fatal("background query changed business database settings")
	}
	if gdb.DBFromCtx(ctx) != nil {
		t.Fatal("background model changed its caller context")
	}
	business := db.Ctx(context.Background())
	if business.GetCore().GetLogger() != logger {
		t.Fatal("business query inherited the background logger")
	}
	cancel()
	if !errors.Is(model.GetCtx().Err(), context.Canceled) {
		t.Fatal("query lost caller cancellation")
	}
}

func testBackendDB(t *testing.T) gdb.DB {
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
	return db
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
