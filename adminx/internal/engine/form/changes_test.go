package form

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestChangedColumns(t *testing.T) {
	row := gdb.Record{
		"name": gvar.New("saved"),
		"count": gvar.New(int64(2)),
		"code": gvar.New("001"),
		"config": gvar.New(`{"b":2,"a":1}`),
		"nullable": gvar.New(nil),
		"flag": gvar.New(int64(1)),
	}
	data := gdb.Map{
		"name": "saved",
		"count": float64(2),
		"code": "1",
		"config": map[string]any{"a": float64(1), "b": 2},
		"nullable": "",
		"flag": 0,
		"new": "value",
	}
	want := gdb.Map{"code": "1", "nullable": "", "flag": 0, "new": "value"}
	if got := ChangedColumns(data, row); !reflect.DeepEqual(got, want) {
		t.Fatalf("changed columns = %#v, want %#v", got, want)
	}
	if sameColumnValue(gdb.Raw("saved"), "saved") {
		t.Fatal("SQL expressions must not be treated as literal values")
	}
}
