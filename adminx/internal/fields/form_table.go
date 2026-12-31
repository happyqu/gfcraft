package fields

// ---------------------------------------------------------------------------
// FormTable
// ---------------------------------------------------------------------------

type FormTable struct{ field FormField }

func NewFormTable(field FormField) *FormTable { return &FormTable{field: field} }

func (f *FormTable) Required() *FormTable         { f.field.SetRequired(); return f }
func (f *FormTable) Default(value any) *FormTable { f.field.SetDefault(value); return f }
func (f *FormTable) Help(text string) *FormTable  { f.field.SetHelp(text); return f }
func (f *FormTable) Disabled() *FormTable         { f.field.SetDisabled(); return f }
func (f *FormTable) Min(min int) *FormTable {
	f.field.SetProp("min", min)
	return f
}
func (f *FormTable) Max(max int) *FormTable {
	f.field.SetProp("max", max)
	return f
}
func (f *FormTable) VisibleWhen(field, operator string, value any) *FormTable {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

// Columns 使用列 builder 设置 table 定义。
func (f *FormTable) Columns(build func(*TableColumns)) *FormTable {
	builder := &TableColumns{}
	if build != nil {
		build(builder)
	}
	f.field.SetProp("columns", builder.toMaps())
	return f
}

// ---------------------------------------------------------------------------
// TableColumns — Table 子表格列 builder
// ---------------------------------------------------------------------------

// TableColumns 收集 Table 子表格的列定义。
type TableColumns struct {
	items []*TableColumn
}

func (b *TableColumns) add(name, columnType string, label ...string) *TableColumn {
	column := newTableColumn(name, columnType, label...)
	b.items = append(b.items, column)
	return column
}

func (b *TableColumns) Text(name string, label ...string) *TableColumn {
	return b.add(name, "text", label...)
}

func (b *TableColumns) Number(name string, label ...string) *TableColumn {
	return b.add(name, "number", label...)
}

func (b *TableColumns) Select(name string, label ...string) *TableColumn {
	return b.add(name, "select", label...)
}

func (b *TableColumns) Textarea(name string, label ...string) *TableColumn {
	return b.add(name, "textarea", label...)
}

func (b *TableColumns) Radio(name string, label ...string) *TableColumn {
	return b.add(name, "radio", label...)
}

func (b *TableColumns) Checkbox(name string, label ...string) *TableColumn {
	return b.add(name, "checkbox", label...)
}

func (b *TableColumns) Switch(name string, label ...string) *TableColumn {
	column := b.add(name, "switch", label...)
	column.Props["activeValue"] = 1
	column.Props["inactiveValue"] = 0
	return column
}

func (b *TableColumns) Date(name string, label ...string) *TableColumn {
	return b.add(name, "date", label...)
}

func (b *TableColumns) Datetime(name string, label ...string) *TableColumn {
	return b.add(name, "datetime", label...)
}

func (b *TableColumns) Time(name string, label ...string) *TableColumn {
	return b.add(name, "time", label...)
}

func (b *TableColumns) Month(name string, label ...string) *TableColumn {
	return b.add(name, "month", label...)
}

func (b *TableColumns) Color(name string, label ...string) *TableColumn {
	return b.add(name, "color", label...)
}

func (b *TableColumns) Image(name string, label ...string) *TableColumn {
	return b.add(name, "image", label...)
}

func (b *TableColumns) toMaps() []map[string]any {
	schemas := make([]map[string]any, 0, len(b.items))
	for _, column := range b.items {
		schemas = append(schemas, column.toMap())
	}
	return schemas
}

// TableColumn 描述 Table 子表格的一个列。
type TableColumn struct {
	Name  string
	Label string
	Type  string
	opts  any
	def   any
	req   bool
	Props map[string]any
}

func newTableColumn(name, columnType string, label ...string) *TableColumn {
	RequireFieldName(name)
	column := &TableColumn{
		Name:  name,
		Label: name,
		Type:  columnType,
		Props: map[string]any{},
	}
	if len(label) > 0 && label[0] != "" {
		column.Label = label[0]
	}
	return column
}

func (c *TableColumn) Options(options any) *TableColumn { c.opts = options; return c }
func (c *TableColumn) Default(value any) *TableColumn   { c.def = value; return c }
func (c *TableColumn) Required() *TableColumn           { c.req = true; return c }
func (c *TableColumn) Format(format string) *TableColumn {
	c.Props["valueFormat"] = phpToElementFormat(format)
	return c
}

func (c *TableColumn) From(table, valueField, labelField string) *TableColumn {
	c.Props["source"] = map[string]any{
		"type":       "table",
		"table":      table,
		"valueField": valueField,
		"labelField": labelField,
	}
	return c
}
func (c *TableColumn) Searchable() *TableColumn {
	c.Props["searchable"] = true
	return c
}
func (c *TableColumn) Limit(limit int) *TableColumn {
	if limit > 0 {
		c.Props["limit"] = limit
	}
	return c
}
func (c *TableColumn) ParentOptions(parentField, valueField, labelField string) *TableColumn {
	c.Props["parentOptions"] = map[string]any{
		"field":      parentField,
		"valueField": valueField,
		"labelField": labelField,
	}
	return c
}

func (c *TableColumn) toMap() map[string]any {
	m := map[string]any{
		"name":  c.Name,
		"label": c.Label,
		"type":  c.Type,
	}
	if c.opts != nil {
		m["options"] = c.opts
	}
	if c.def != nil {
		m["default"] = c.def
	}
	if c.req {
		m["required"] = true
	}
	if len(c.Props) > 0 {
		m["props"] = c.Props
	}
	return m
}

// Cropper 设置裁剪配置。enabled=true 启用裁剪，aspectRatio 设置裁剪比例。
func (c *TableColumn) Cropper(enabled bool, aspectRatio ...float64) *TableColumn {
	c.setCropperProp("enabled", enabled)
	if len(aspectRatio) > 0 {
		c.setCropperProp("aspectRatio", aspectRatio[0])
	}
	return c
}

func (c *TableColumn) CropperAspectRatio(value float64) *TableColumn {
	c.setCropperProp("aspectRatio", value)
	return c
}
func (c *TableColumn) CropperOutput(width, height int) *TableColumn {
	if width > 0 {
		c.setCropperProp("outputWidth", width)
	}
	if height > 0 {
		c.setCropperProp("outputHeight", height)
	}
	return c
}
func (c *TableColumn) CropperInitialCoverage(value float64) *TableColumn {
	c.setCropperProp("initialCoverage", value)
	return c
}
func (c *TableColumn) CropperOutputType(value string) *TableColumn {
	c.setCropperProp("outputType", value)
	return c
}
func (c *TableColumn) CropperOutputQuality(value float64) *TableColumn {
	c.setCropperProp("outputQuality", value)
	return c
}
func (c *TableColumn) CropperTransform(rotatable, scalable, skewable, translatable bool) *TableColumn {
	c.setCropperProp("rotatable", rotatable)
	c.setCropperProp("scalable", scalable)
	c.setCropperProp("skewable", skewable)
	c.setCropperProp("translatable", translatable)
	return c
}
func (c *TableColumn) CropperSelection(movable, resizable, zoomable bool) *TableColumn {
	c.setCropperProp("movable", movable)
	c.setCropperProp("resizable", resizable)
	c.setCropperProp("zoomable", zoomable)
	return c
}

func (c *TableColumn) setCropperProp(key string, value any) {
	cropper := ensureCropperProps(c.Props)
	cropper[key] = value
}

// Removable 设置是否可删除已上传图片。
func (c *TableColumn) Removable(removable bool) *TableColumn {
	c.Props["removable"] = removable
	return c
}
