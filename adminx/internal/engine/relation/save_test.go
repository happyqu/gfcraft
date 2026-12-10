package relation

import (
	"reflect"
	"testing"
)

func TestRelationChildKeys(t *testing.T) {
	tests := []struct {
		name string
		raw  any
		want []string
	}{
		{name: "nil defaults id", raw: nil, want: []string{"id"}},
		{name: "empty string slice defaults id", raw: []string{}, want: []string{"id"}},
		{name: "string slice", raw: []string{"sku_id", "spec_id"}, want: []string{"sku_id", "spec_id"}},
		{name: "interface slice", raw: []any{"sku_id", "spec_id"}, want: []string{"sku_id", "spec_id"}},
		{name: "interface slice skips empty and non string", raw: []any{"sku_id", "", 1}, want: []string{"sku_id"}},
		{name: "interface slice without valid keys defaults id", raw: []any{"", 1}, want: []string{"id"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := relationChildKeys(tt.raw)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("relationChildKeys() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestMapKeyValueUsesConfiguredKeysOnly(t *testing.T) {
	row := map[string]any{"id": 9, "sku_id": 3, "spec_id": 5}
	keys := relationChildKeys([]any{"sku_id", "spec_id"})

	got := mapKeyValue(row, keys)
	want := "1:31:5"
	if got != want {
		t.Fatalf("mapKeyValue() = %q, want %q", got, want)
	}
}
