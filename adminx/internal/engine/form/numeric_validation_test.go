package form

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"
	"math"
	"testing"
)

func TestListItemLimits(t *testing.T) {
	form := pageconfig.NewForm()
	form.List("tags", "标签").Min(1).Max(2)
	if err := ValidateFormData(context.Background(), nil, form, map[string]any{"tags": []any{}}, 1, map[string]any{}); err != nil {
		t.Fatalf("omitted list blocked partial update: %v", err)
	}
	for _, tc := range []struct {
		value any
		valid bool
	}{
		{nil, false}, {"invalid", false}, {[]any{}, false}, {[]any{"a"}, true},
		{[]string{"a", "b"}, true}, {[]any{"a", "b", "c"}, false},
	} {
		err := ValidateFormData(context.Background(), nil, form, map[string]any{"tags": tc.value}, 0)
		if (err == nil) != tc.valid {
			t.Errorf("tags=%#v: validation error=%v", tc.value, err)
		}
		_, err = CleanNestedValue(context.Background(), form.Fields[0], tc.value)
		if (err == nil) != tc.valid {
			t.Errorf("tags=%#v: clean error=%v", tc.value, err)
		}
	}
}

func TestFormNumericMinimum(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		key   string
		min   int
		value any
		valid bool
	}{
		{"negative count", "count", "count", 0, -1, false},
		{"negative total", "total", "total", 0, float64(-1), false},
		{"negative string", "count", "count", 0, "-1", false},
		{"negative fraction", "count", "count", 0, -0.5, false},
		{"zero capacity", "total", "total", 0, 0, true},
		{"zero string", "count", "count", 0, "0", true},
		{"positive count", "count", "count", 0, 10, true},
		{"negative date ID", "date_id", "date_id", 1, -1, false},
		{"zero date ID", "date_id", "date_id", 1, 0, false},
		{"positive date ID", "date_id", "date_id", 1, float64(1), true},
		{"positive string ID", "date_id", "date_id", 1, "12", true},
		{"not a number", "count", "count", 0, "invalid", false},
		{"NaN", "count", "count", 0, math.NaN(), false},
		{"infinity", "count", "count", 0, math.Inf(1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := pageconfig.NewForm()
			form.Number(tc.field, "数值").Rule("min", tc.min, "不能小于下限")
			err := ValidateFormData(context.Background(), nil, form, map[string]any{tc.key: tc.value}, 0)
			if (err == nil) != tc.valid {
				t.Fatalf("value=%v min=%d: error=%v, want valid=%v", tc.value, tc.min, err, tc.valid)
			}
			if !tc.valid && err != nil && (tc.name == "negative count" || tc.name == "zero date ID") && err.Error() != "不能小于下限" {
				t.Fatalf("custom validation message lost: %v", err)
			}
			schema := schemaadmin.BuildFormSchema(form)
			if schema.Fields[0].Props["min"] != tc.min {
				t.Fatalf("number input minimum = %v, want %d", schema.Fields[0].Props["min"], tc.min)
			}
		})
	}
}

func TestOptionalNumericMinimumAllowsOmittedValue(t *testing.T) {
	form := pageconfig.NewForm()
	form.Number("count").Default(0).Rule("min", 0, "不能小于0")
	if err := ValidateFormData(context.Background(), nil, form, map[string]any{}, 0); err != nil {
		t.Fatalf("optional default rejected: %v", err)
	}
}
