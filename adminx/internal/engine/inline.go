package engine

import (
	"bytes"
	"encoding/json"

	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

// Serialize before hooks run so in-place changes to nested maps/slices are
// detected without sharing pointers with the validation snapshot.
func snapshotInlineData(data pageconfig.FormData) (map[string]json.RawMessage, error) {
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
// Synchronize aliases so a hook using a SQL column name updates the same value
// as one using the client field name.
func inlineWriteData(configured *pageconfig.Form, baseline map[string]json.RawMessage, data pageconfig.FormData, pending map[string]any) (map[string]any, error) {
	writes := map[string]any{}
	for _, field := range pageconfig.FormDataFields(configured) {
		_, selected := form.InputFieldValue(field, pending)
		value, present := form.InputFieldValue(field, map[string]any(data))
		keys := []string{pageconfig.ClientFieldName(field.Name), field.Name, pageconfig.FieldColumn(field.Field)}
		for _, key := range keys {
			current, ok := data[key]
			if !ok {
				continue
			}
			encoded, err := json.Marshal(current)
			if err != nil {
				return nil, err
			}
			original, existed := baseline[key]
			if !existed || !bytes.Equal(original, encoded) {
				value, present, selected = current, true, true
				break
			}
		}
		if !selected || !present {
			continue
		}
		writes[pageconfig.ClientFieldName(field.Name)] = value
		for _, key := range keys {
			data[key] = value
		}
	}
	return writes, nil
}
