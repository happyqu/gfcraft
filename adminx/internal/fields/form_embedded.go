package fields

// ---------------------------------------------------------------------------
// FormEmbeds
// ---------------------------------------------------------------------------

type FormEmbeds struct{ field FormField }

func NewFormEmbeds(field FormField) *FormEmbeds { return &FormEmbeds{field: field} }

func (f *FormEmbeds) Required() *FormEmbeds         { f.field.SetRequired(); return f }
func (f *FormEmbeds) Default(value any) *FormEmbeds { f.field.SetDefault(value); return f }
func (f *FormEmbeds) Help(text string) *FormEmbeds  { f.field.SetHelp(text); return f }
func (f *FormEmbeds) Disabled() *FormEmbeds         { f.field.SetDisabled(); return f }
func (f *FormEmbeds) VisibleWhen(field, operator string, value any) *FormEmbeds {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

// Fields 使用子字段 builder 设置 embeds 定义。
func (f *FormEmbeds) Fields(build func(*EmbeddedFields)) *FormEmbeds {
	builder := &EmbeddedFields{}
	if build != nil {
		build(builder)
	}
	f.field.SetProp("fields", builder.toMaps())
	return f
}

// ---------------------------------------------------------------------------
// EmbeddedFields — Embeds/HasOne/HasMany 子字段 builder
// ---------------------------------------------------------------------------

// EmbeddedFields 收集 Embeds、HasOne 或 HasMany 的子字段定义。
type EmbeddedFields struct {
	items []*EmbeddedField
}

func (b *EmbeddedFields) add(name, fieldType string, label ...string) *EmbeddedField {
	field := newEmbeddedField(name, fieldType, label...)
	b.items = append(b.items, field)
	return field
}

func (b *EmbeddedFields) Text(name string, label ...string) *EmbeddedField {
	return b.add(name, "text", label...)
}

func (b *EmbeddedFields) Number(name string, label ...string) *EmbeddedField {
	return b.add(name, "number", label...)
}

func (b *EmbeddedFields) Select(name string, label ...string) *EmbeddedField {
	return b.add(name, "select", label...)
}

func (b *EmbeddedFields) Textarea(name string, label ...string) *EmbeddedField {
	return b.add(name, "textarea", label...)
}

func (b *EmbeddedFields) Radio(name string, label ...string) *EmbeddedField {
	return b.add(name, "radio", label...)
}

func (b *EmbeddedFields) Checkbox(name string, label ...string) *EmbeddedField {
	return b.add(name, "checkbox", label...)
}

func (b *EmbeddedFields) Switch(name string, label ...string) *EmbeddedField {
	field := b.add(name, "switch", label...)
	field.Props["activeValue"] = 1
	field.Props["inactiveValue"] = 0
	return field
}

func (b *EmbeddedFields) Date(name string, label ...string) *EmbeddedField {
	return b.add(name, "date", label...)
}

func (b *EmbeddedFields) Datetime(name string, label ...string) *EmbeddedField {
	return b.add(name, "datetime", label...)
}

func (b *EmbeddedFields) Time(name string, label ...string) *EmbeddedField {
	return b.add(name, "time", label...)
}

func (b *EmbeddedFields) Month(name string, label ...string) *EmbeddedField {
	return b.add(name, "month", label...)
}

func (b *EmbeddedFields) Color(name string, label ...string) *EmbeddedField {
	return b.add(name, "color", label...)
}

func (b *EmbeddedFields) Image(name string, label ...string) *EmbeddedField {
	return b.add(name, "image", label...)
}

func (b *EmbeddedFields) Table(name string, label ...string) *EmbeddedField {
	return b.add(name, "table", label...)
}

func (b *EmbeddedFields) toMaps() []map[string]any {
	schemas := make([]map[string]any, 0, len(b.items))
	for _, field := range b.items {
		schemas = append(schemas, field.toMap())
	}
	return schemas
}

// EmbeddedField 描述 Embeds、HasOne 或 HasMany 的一个子字段。
type EmbeddedField struct {
	Name  string
	Label string
	Type  string
	opts  any
	def   any
	req   bool
	Props map[string]any
}

func newEmbeddedField(name, fieldType string, label ...string) *EmbeddedField {
	RequireFieldName(name)
	field := &EmbeddedField{
		Name:  name,
		Label: name,
		Type:  fieldType,
		Props: map[string]any{},
	}
	if len(label) > 0 && label[0] != "" {
		field.Label = label[0]
	}
	return field
}

func (f *EmbeddedField) Options(options any) *EmbeddedField { f.opts = options; return f }
func (f *EmbeddedField) Default(value any) *EmbeddedField   { f.def = value; return f }
func (f *EmbeddedField) Required() *EmbeddedField           { f.req = true; return f }

func (f *EmbeddedField) Format(format string) *EmbeddedField {
	f.Props["valueFormat"] = phpToElementFormat(format)
	return f
}

func (f *EmbeddedField) toMap() map[string]any {
	m := map[string]any{
		"name":  f.Name,
		"label": f.Label,
		"type":  f.Type,
	}
	if f.opts != nil {
		m["options"] = f.opts
	}
	if f.def != nil {
		m["default"] = f.def
	}
	if f.req {
		m["required"] = true
	}
	if len(f.Props) > 0 {
		m["props"] = f.Props
	}
	return m
}

func (f *EmbeddedField) Columns(build func(*TableColumns)) *EmbeddedField {
	builder := &TableColumns{}
	if build != nil {
		build(builder)
	}
	f.Props["columns"] = builder.toMaps()
	return f
}

// Cropper 设置裁剪配置。enabled=true 启用裁剪，aspectRatio 设置裁剪比例。
func (f *EmbeddedField) Cropper(enabled bool, aspectRatio ...float64) *EmbeddedField {
	f.setCropperProp("enabled", enabled)
	if len(aspectRatio) > 0 {
		f.setCropperProp("aspectRatio", aspectRatio[0])
	}
	return f
}

func (f *EmbeddedField) CropperAspectRatio(value float64) *EmbeddedField {
	f.setCropperProp("aspectRatio", value)
	return f
}
func (f *EmbeddedField) CropperOutput(width, height int) *EmbeddedField {
	if width > 0 {
		f.setCropperProp("outputWidth", width)
	}
	if height > 0 {
		f.setCropperProp("outputHeight", height)
	}
	return f
}
func (f *EmbeddedField) CropperInitialCoverage(value float64) *EmbeddedField {
	f.setCropperProp("initialCoverage", value)
	return f
}
func (f *EmbeddedField) CropperOutputType(value string) *EmbeddedField {
	f.setCropperProp("outputType", value)
	return f
}
func (f *EmbeddedField) CropperOutputQuality(value float64) *EmbeddedField {
	f.setCropperProp("outputQuality", value)
	return f
}
func (f *EmbeddedField) CropperTransform(rotatable, scalable, skewable, translatable bool) *EmbeddedField {
	f.setCropperProp("rotatable", rotatable)
	f.setCropperProp("scalable", scalable)
	f.setCropperProp("skewable", skewable)
	f.setCropperProp("translatable", translatable)
	return f
}
func (f *EmbeddedField) CropperSelection(movable, resizable, zoomable bool) *EmbeddedField {
	f.setCropperProp("movable", movable)
	f.setCropperProp("resizable", resizable)
	f.setCropperProp("zoomable", zoomable)
	return f
}

func (f *EmbeddedField) setCropperProp(key string, value any) {
	cropper := ensureCropperProps(f.Props)
	cropper[key] = value
}

// Removable 设置是否可删除已上传图片。
func (f *EmbeddedField) Removable(removable bool) *EmbeddedField {
	f.Props["removable"] = removable
	return f
}

// ---------------------------------------------------------------------------
// FormHasMany — 一对多表单（JSON 对象数组）
// ---------------------------------------------------------------------------

// FormHasMany 描述 has_many 类型字段，存储为 JSON 对象数组。
// 每个元素是一个由 Fields() 定义的子表单对象。
type FormHasMany struct{ field FormField }

func NewFormHasMany(field FormField) *FormHasMany { return &FormHasMany{field: field} }

func (f *FormHasMany) Required() *FormHasMany         { f.field.SetRequired(); return f }
func (f *FormHasMany) Default(value any) *FormHasMany { f.field.SetDefault(value); return f }
func (f *FormHasMany) Help(text string) *FormHasMany  { f.field.SetHelp(text); return f }
func (f *FormHasMany) Disabled() *FormHasMany         { f.field.SetDisabled(); return f }
func (f *FormHasMany) Min(min int) *FormHasMany {
	f.field.SetProp("min", min)
	return f
}
func (f *FormHasMany) Max(max int) *FormHasMany {
	f.field.SetProp("max", max)
	return f
}

// Table 设置关联子表名（关系型一对多模式）。
func (f *FormHasMany) Table(table string) *FormHasMany {
	f.field.SetProp("table", table)
	return f
}

// ForeignKey 设置关联外键字段名（子表列名）。
func (f *FormHasMany) ForeignKey(fk string) *FormHasMany {
	f.field.SetProp("foreignKey", fk)
	return f
}

// ParentKey 设置主表关联字段名，默认为主键 "id"。
// 用于子表通过非主键字段关联主表的场景，如子表 a_type 对应主表 type。
func (f *FormHasMany) ParentKey(parentKey string) *FormHasMany {
	f.field.SetProp("parentKey", parentKey)
	return f
}

// ChildKey 设置子表用于判断新增/更新的唯一标识字段，默认 "id"。
// 可指定多个字段作为联合键，如 ChildKey("date") 或 ChildKey("province", "city")。
func (f *FormHasMany) ChildKey(keys ...string) *FormHasMany {
	f.field.SetProp("childKey", keys)
	return f
}

func (f *FormHasMany) VisibleWhen(fieldName, operator string, value any) *FormHasMany {
	f.field.AddVisibleWhen(fieldName, operator, value)
	return f
}

// Fields 使用子字段 builder 设置 has_many 定义。
func (f *FormHasMany) Fields(build func(*EmbeddedFields)) *FormHasMany {
	builder := &EmbeddedFields{}
	if build != nil {
		build(builder)
	}
	f.field.SetProp("fields", builder.toMaps())
	return f
}

// ---------------------------------------------------------------------------
// FormHasOne — 一对一关联表单
// ---------------------------------------------------------------------------

// FormHasOne 描述 has_one 类型字段，存储为单个 JSON 对象（JSON 模式）或关联子表记录（关系型模式）。
type FormHasOne struct{ field FormField }

func NewFormHasOne(field FormField) *FormHasOne { return &FormHasOne{field: field} }

func (f *FormHasOne) Required() *FormHasOne         { f.field.SetRequired(); return f }
func (f *FormHasOne) Default(value any) *FormHasOne { f.field.SetDefault(value); return f }
func (f *FormHasOne) Help(text string) *FormHasOne  { f.field.SetHelp(text); return f }
func (f *FormHasOne) Disabled() *FormHasOne         { f.field.SetDisabled(); return f }
func (f *FormHasOne) Table(table string) *FormHasOne {
	f.field.SetProp("table", table)
	return f
}
func (f *FormHasOne) ForeignKey(fk string) *FormHasOne {
	f.field.SetProp("foreignKey", fk)
	return f
}
func (f *FormHasOne) ParentKey(parentKey string) *FormHasOne {
	f.field.SetProp("parentKey", parentKey)
	return f
}
func (f *FormHasOne) ChildKey(keys ...string) *FormHasOne {
	f.field.SetProp("childKey", keys)
	return f
}
func (f *FormHasOne) VisibleWhen(fieldName, operator string, value any) *FormHasOne {
	f.field.AddVisibleWhen(fieldName, operator, value)
	return f
}

// Fields 使用子字段 builder 设置 has_one 定义。
func (f *FormHasOne) Fields(build func(*EmbeddedFields)) *FormHasOne {
	builder := &EmbeddedFields{}
	if build != nil {
		build(builder)
	}
	f.field.SetProp("fields", builder.toMaps())
	return f
}
