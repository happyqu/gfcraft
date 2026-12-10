package pageconfig

// Expand controls backed by multiple columns for reads, writes, validation,
// and hook snapshots. Schema generation retains the single UI control.
func formDataFields(form *Form) []*FormField {
	if form == nil {
		return nil
	}
	result := make([]*FormField, 0, len(form.Fields))
	for _, field := range form.Fields {
		targets := mappedFormTargets(field)
		if len(targets) == 0 {
			result = append(result, field)
			continue
		}
		for _, name := range targets {
			child := *field
			child.Name, child.Column, child.Alias = name, "", ""
			child.Type = FormFieldText
			result = append(result, &child)
		}
	}
	return result
}

func mappedFormTargets(field *FormField) []string {
	if field.Type == FormFieldCascader && field.Props["area"] == true {
		targets, _ := field.Props["targetFields"].([]string)
		return targets
	}
	switch field.Type {
	case FormFieldDateRange, FormFieldDatetimeRange, FormFieldTimeRange:
		if targets, ok := field.Props["rangeFields"].([]string); ok && len(targets) == 2 {
			return targets
		}
	}
	return nil
}
