package relation

import (
	"context"
	"reflect"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/fields"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

type keyTestPage struct {
	pageconfig.BasePage
	form *pageconfig.Form
}

func (p *keyTestPage) Form() *pageconfig.Form { return p.form }

func (p *keyTestPage) Grid() *pageconfig.Grid     { return nil }
func (p *keyTestPage) Filter() *pageconfig.Filter { return nil }

func TestCompositeChildKeysAreUnambiguousAndMatchDatabaseValues(t *testing.T) {
	keys := []string{"a", "b"}
	first := map[string]any{"a": "x||y", "b": "z"}
	second := map[string]any{"a": "x", "b": "y||z"}
	if mapKeyValue(first, keys) == mapKeyValue(second, keys) {
		t.Fatal("different tuples collide")
	}
	if mapKeyValue(map[string]any{"a": 3.0, "b": "中文:||"}, keys) != childKeyValue(gdb.Record{"a": gvar.New(3), "b": gvar.New("中文:||")}, keys) {
		t.Fatal("JSON values no longer match database keys")
	}
	if err := validateSubmittedChildKeys([]map[string]any{first, second}, keys); err != nil {
		t.Fatal(err)
	}
	if err := validateSubmittedChildKeys([]map[string]any{{"id": 0}, {}, {"id": 0}}, []string{"id"}); err != nil {
		t.Fatalf("new rows rejected: %v", err)
	}
}

func TestDuplicateChildKeysFailBeforeDatabaseAccess(t *testing.T) {
	for _, key := range []string{"id", "code"} {
		form := pageconfig.NewForm()
		form.HasMany("items").Table("child").ForeignKey("parent_id").ChildKey(key).Fields(func(f *fields.EmbeddedFields) {
			f.Text("code")
		})
		p := &keyTestPage{BasePage: pageconfig.NewBasePage("test"), form: form}
		value := any("same")
		if key == "id" {
			value = 7
		}
		_, err := SaveHasMany(context.Background(), nil, p, 1, map[string]any{"items": []any{map[string]any{key: value}, map[string]any{key: value}}})
		if err == nil || !reflect.DeepEqual(err.Error(), "关联数据不能包含重复标识") {
			t.Fatalf("duplicate %s reached persistence: %v", key, err)
		}
	}
}
