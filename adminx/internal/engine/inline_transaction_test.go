package engine

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
)

// Only transaction control is simulated. Production ORM queries and updates run
// through model hooks; any unhooked SQL fails rather than accessing a database.
type inlineTxState struct{ commits, rollbacks int }
type inlineTxDriver struct {
	*runtimeTestDriver
	state *inlineTxState
}

func (d *inlineTxDriver) New(core *gdb.Core, node *gdb.ConfigNode) (gdb.DB, error) {
	return &inlineTxDriver{runtimeTestDriver: &runtimeTestDriver{Driver: &mysql.Driver{Core: core}}, state: d.state}, nil
}
func (d *inlineTxDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(inlineConnector{d.state}), nil
}

func (d *inlineTxDriver) TableFields(ctx context.Context, table string, schema ...string) (map[string]*gdb.TableField, error) {
	columns, err := d.runtimeTestDriver.TableFields(ctx, table, schema...)
	if err == nil {
		columns["metadata"] = &gdb.TableField{Name: "metadata", Type: "json", Index: 3}
		columns["updated_at"] = &gdb.TableField{Name: "updated_at", Type: "datetime", Index: 4}
	}
	return columns, err
}

type inlineConnector struct{ state *inlineTxState }

func (c inlineConnector) Connect(context.Context) (driver.Conn, error) {
	return inlineConn{c.state}, nil
}
func (c inlineConnector) Driver() driver.Driver { return forbiddenSQLDriver{} }

type inlineConn struct{ state *inlineTxState }

func (c inlineConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unhooked SQL forbidden")
}
func (c inlineConn) Close() error              { return nil }
func (c inlineConn) Begin() (driver.Tx, error) { return inlineTx{c.state}, nil }

type inlineTx struct{ state *inlineTxState }

func (tx inlineTx) Commit() error   { tx.state.commits++; return nil }
func (tx inlineTx) Rollback() error { tx.state.rollbacks++; return nil }

type inlinePipelinePage struct {
	pageconfig.BasePage
	form  *pageconfig.Form
	hooks *pageconfig.Hooks
}

func (p *inlinePipelinePage) Form() *pageconfig.Form     { return p.form }
func (p *inlinePipelinePage) Hooks() *pageconfig.Hooks   { return p.hooks }
func (p *inlinePipelinePage) Filter() *pageconfig.Filter { return nil }
func (p *inlinePipelinePage) Grid() *pageconfig.Grid {
	grid := pageconfig.NewGrid()
	grid.Column("name").EditableText()
	return grid
}

var inlineDriverID atomic.Uint64

func TestInlineTransactionalPipeline(t *testing.T) {
	for _, scenario := range []string{"success", "required", "regex", "validator", "hook failure", "missing lock", "stale lock", "out of scope", "empty embeds", "invalid embeds", "preserve embeds", "hook nested mutation"} {
		t.Run(scenario, func(t *testing.T) {
			state := &inlineTxState{}
			name := fmt.Sprintf("adminx_inline_%d", inlineDriverID.Add(1))
			if err := gdb.Register(name, &inlineTxDriver{runtimeTestDriver: &runtimeTestDriver{Driver: &mysql.Driver{}}, state: state}); err != nil {
				t.Fatal(err)
			}
			db, err := gdb.New(gdb.ConfigNode{Type: name, Name: name})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close(context.Background()) })
			var events []string
			writes := 0
			var writtenToken string
			model := db.Model("fixture").Safe().Hook(gdb.HookHandler{
				Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
					if !in.IsTransaction() {
						t.Fatal("inline reads must share the write transaction")
					}
					if scenario == "out of scope" {
						return gdb.Result{}, nil
					}
					if strings.Contains(strings.ToUpper(in.Sql), "COUNT(") {
						return gdb.Result{{"count": gvar.New(0)}}, nil
					}
					var metadata any = `{"title":"saved","extra":"keep-me"}`
					if scenario == "empty embeds" {
						metadata = ""
					}
					if scenario == "invalid embeds" {
						metadata = "{malformed"
					}
					return gdb.Result{{"id": gvar.New(1), "name": gvar.New("saved"), "status": gvar.New(1), "metadata": gvar.New(metadata), "updated_at": gvar.New("2025-01-01 00:00:00")}}, nil
				},
				Update: func(ctx context.Context, in *gdb.HookUpdateInput) (sql.Result, error) {
					if !in.IsTransaction() {
						t.Fatal("inline update must be transactional")
					}
					writes++
					data := gconv.Map(in.Data)
					writtenToken = gconv.String(data["updated_at"])
					if gconv.String(data["name"]) != "CHANGED" {
						t.Fatalf("saving hook transformation lost: %#v", in.Data)
					}
					if scenario == "hook nested mutation" {
						if gconv.Map(data["metadata"])["title"] != "hook title" {
							t.Fatalf("nested hook change lost: %#v", data)
						}
					} else if _, ok := data["metadata"]; ok {
						t.Fatalf("untouched nested field was rewritten: %#v", data)
					}
					if scenario == "stale lock" {
						return driver.RowsAffected(0), nil
					}
					return driver.RowsAffected(1), nil
				},
			})
			form := pageconfig.NewForm()
			form.Text("name", "Name").Required().Regex(`^[a-z]+$`, "invalid name")
			form.Hidden("status").OptimisticLock()
			if scenario == "success" {
				form.Hidden("updated_at").OptimisticLock()
			}
			form.Embeds("metadata").Fields(func(f *fields.EmbeddedFields) {
				f.Text("title").Required()
			})
			form.Validator(func(ctx context.Context, data pageconfig.FormData) error {
				events = append(events, "validate")
				if scenario == "validator" {
					return errors.New("business validation failed")
				}
				return nil
			})
			p := &inlinePipelinePage{BasePage: pageconfig.NewBasePage("test:inline").WithDao(runtimeTestDAO{model}), form: form}
			p.hooks = pageconfig.NewHooks().Submitted(func(ctx context.Context, tx gdb.TX, data pageconfig.FormData) error {
				if tx == nil {
					t.Fatal("missing submitted transaction")
				}
				events = append(events, "submitted")
				return nil
			}).Saving(func(ctx context.Context, tx gdb.TX, data pageconfig.FormData) (*pageconfig.FormResult, error) {
				events = append(events, "saving")
				data.Set("name", strings.ToUpper(data.String("name")))
				if scenario == "hook nested mutation" {
					data["metadata"].(map[string]any)["title"] = "hook title"
				}
				return nil, nil
			}).Saved(func(ctx context.Context, tx gdb.TX, data pageconfig.ModelData) (*pageconfig.FormResult, error) {
				events = append(events, "saved")
				if scenario == "hook failure" {
					return nil, errors.New("saved hook failed")
				}
				return &pageconfig.FormResult{RefreshGrid: pageconfig.Bool(false)}, nil
			}).Committed(func(ctx context.Context, tx gdb.TX, data pageconfig.ModelData) (*pageconfig.FormResult, error) {
				if state.commits != 1 {
					t.Fatal("committed hook ran before commit")
				}
				events = append(events, "committed")
				return &pageconfig.FormResult{Message: "hook saved"}, nil
			})
			req := &InlineUpdateInput{ID: 1, Field: "name", Value: "changed", Locks: map[string]any{"status": 1}}
			if scenario == "success" {
				req.Locks["updated_at"] = "2025-01-01 00:00:00"
			}
			if scenario == "required" {
				req.Value = ""
			}
			if scenario == "regex" {
				req.Value = "123"
			}
			if scenario == "missing lock" {
				req.Locks = nil
			}
			if scenario == "stale lock" {
				req.Locks["status"] = 0
			}
			result, err := InlineUpdate(context.Background(), p, req)
			if scenario == "success" || scenario == "empty embeds" || scenario == "invalid embeds" || scenario == "preserve embeds" || scenario == "hook nested mutation" {
				if err != nil {
					t.Fatal(err)
				}
				if state.commits != 1 || state.rollbacks != 0 || writes != 1 {
					t.Fatalf("transaction state: %#v, writes=%d", state, writes)
				}
				if !reflect.DeepEqual(events, []string{"submitted", "validate", "saving", "saved", "committed"}) {
					t.Fatalf("events: %#v", events)
				}
				if result.Message != "hook saved" || result.RefreshGrid == nil || *result.RefreshGrid {
					t.Fatalf("hook response lost: %#v", result)
				}
				if scenario == "success" && (writtenToken == "" || result.Locks["updated_at"] != writtenToken || len(result.Locks) != 1) {
					t.Fatalf("written token %q, returned locks %v", writtenToken, result.Locks)
				}
			} else {
				if err == nil || state.commits != 0 || state.rollbacks != 1 {
					t.Fatalf("expected rollback: err=%v, state=%#v", err, state)
				}
				if scenario != "hook failure" && scenario != "stale lock" && writes != 0 {
					t.Fatal("invalid input reached SQL update")
				}
				for _, event := range events {
					if event == "committed" {
						t.Fatal("committed hook ran on failure")
					}
				}
			}
		})
	}
}
