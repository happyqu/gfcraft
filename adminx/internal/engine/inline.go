package engine

import (
	"bytes"
	"encoding/json"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// Serialize before hooks run so in-place changes to nested maps/slices are
// detected without sharing pointers with the validation snapshot.
func snapshotUpdateData(data pageconfig.FormData) (map[string]json.RawMessage, error) {
	snapshot := make(map[string]json.RawMessage, len(data))
	for key, value := range data {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		snapshot[key] = encoded
	}
	return snapshot, nil
}

// Hydrated values are read context, not an instruction to rewrite the row.
// Carry forward explicit writes and add only fields changed by business hooks.
func updateWriteData(configured *pageconfig.Form, baseline map[string]json.RawMessage, data pageconfig.FormData, pending map[string]any) (map[string]any, error) {
	writes := map[string]any{}
	for _, field := range pageconfig.FormDataFields(configured) {
		name := field.Name
		value, present := data[name]
		if !present {
			continue
		}
		_, selected := pending[name]
		if !selected {
			encoded, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			original, existed := baseline[name]
			selected = !existed || !bytes.Equal(original, encoded)
		}
		if selected {
			writes[name] = value
		}
	}
	return writes, nil
}
