package form

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
	"regexp"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// ChangedColumns retains only writes that differ from the locked database row.
// Unrecognized representations are conservatively written instead of discarded.
func ChangedColumns(data gdb.Map, record gdb.Record, fields []*pageconfig.FormField) gdb.Map {
	changes := make(gdb.Map, len(data))
	numeric := map[string]bool{}
	for _, field := range fields {
		if field.Type == pageconfig.FormFieldNumber {
			numeric[pageconfig.FieldColumn(field.Field)] = true
		}
	}
	for column, value := range data {
		stored, ok := record[column]
		if ok && stored != nil {
			if sameColumnValue(value, stored.Val()) || (numeric[column] && sameNumericColumnValue(value, stored.Val())) {
				continue
			}
		}
		changes[column] = value
	}
	return changes
}

var decimalColumnPattern = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?package form

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
	"regexp"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// ChangedColumns retains only writes that differ from the locked database row.
// Unrecognized representations are conservatively written instead of discarded.
)

func sameNumericColumnValue(value, stored any) bool {
	parse := func(v any) (*big.Rat, bool) {
		if v == nil {
			return nil, false
		}
		if _, raw := v.(gdb.Raw); raw {
			return nil, false
		}
		text := gconv.String(v)
		if len(text) > 128 || !decimalColumnPattern.MatchString(text) {
			return nil, false
		}
		return new(big.Rat).SetString(text)
	}
	a, ok := parse(value)
	b, otherOK := parse(stored)
	return ok && otherOK && a.Cmp(b) == 0
}

func sameColumnValue(value, stored any) bool {
	if _, raw := value.(gdb.Raw); raw {
		return false
	}
	if reflect.DeepEqual(value, stored) {
		return true
	}
	want, err := json.Marshal(value)
	if err != nil {
		return false
	}
	got, err := json.Marshal(stored)
	if err == nil && bytes.Equal(want, got) {
		return true
	}
	// Drivers may return textual columns as bytes. Compare JSON objects/arrays
	// with their encoded database values without coercing strings, NULL or zero.
	if raw, ok := stored.([]byte); ok {
		stored = string(raw)
	}
	text, ok := stored.(string)
	if !ok {
		return false
	}
	if literal, ok := value.(string); ok {
		return literal == text
	}
	if len(want) == 0 || (want[0] != '{' && want[0] != '[') || !json.Valid([]byte(text)) {
		return false
	}
	decoder := json.NewDecoder(bytes.NewBufferString(text))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return false
	}
	got, err = json.Marshal(decoded)
	return err == nil && bytes.Equal(want, got)
}
