package form

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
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
	if got := ChangedColumns(data, row, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("changed columns = %#v, want %#v", got, want)
	}
	if sameColumnValue(gdb.Raw("saved"), "saved") {
		t.Fatal("SQL expressions must not be treated as literal values")
	}
}

// Numeric equivalence must never be applied to textual business identifiers.
func TestChangedColumnsNumericFields(t *testing.T) {
	configured := pageconfig.NewForm()
	configured.Number("amount")
	configured.Number("large")
	configured.Text("code")
	row := gdb.Record{"amount": gvar.New("12.50"), "large": gvar.New("9007199254740993"), "code": gvar.New("001")}
	data := gdb.Map{"amount": 12.5, "large": "9007199254740992", "code": "1"}
	want := gdb.Map{"large": "9007199254740992", "code": "1"}
	if got := ChangedColumns(data, row, pageconfig.FormDataFields(configured)); !reflect.DeepEqual(got, want) {
		t.Fatalf("changed columns = %#v, want %#v", got, want)
	}
}
