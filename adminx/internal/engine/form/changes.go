package form

import (
	"bytes"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
)

// ChangedColumns retains only writes that differ from the locked database row.
// Unrecognized representations are conservatively written instead of discarded.
func ChangedColumns(data gdb.Map, record gdb.Record) gdb.Map {
	changes := make(gdb.Map, len(data))
	for column, value := range data {
		stored, ok := record[column]
		if !ok || stored == nil || !sameColumnValue(value, stored.Val()) {
			changes[column] = value
		}
	}
	return changes
}

func sameColumnValue(value, stored any) bool {
	if _, raw := value.(gdb.Raw); raw {
		return false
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
