package fields

func (f *FormImage) Removable() *FormImage        { f.field.SetRemovable(); return f }
func (f *FormImage) UniqueName() *FormImage       { f.field.SetUniqueName(); return f }
func (f *FormImage) Required() *FormImage         { f.field.SetRequired(); return f }
func (f *FormImage) Default(value any) *FormImage { f.field.SetDefault(value); return f }
func (f *FormImage) Help(text string) *FormImage  { f.field.SetHelp(text); return f }
func (f *FormImage) Cropper(enabled bool, aspectRatio ...float64) *FormImage {
	f.field.SetCropperEnabled(enabled)
	if len(aspectRatio) > 0 {
		f.field.SetCropperAspectRatio(aspectRatio[0])
	}
	return f
}
func (f *FormImage) CropperAspectRatio(value float64) *FormImage {
	f.field.SetCropperAspectRatio(value)
	return f
}
func (f *FormImage) CropperViewMode(value int) *FormImage {
	f.field.SetCropperViewMode(value)
	return f
}
func (f *FormImage) CropperOutput(width, height int) *FormImage {
	f.field.SetCropperOutput(width, height)
	return f
}
func (f *FormImage) CropperInitialCoverage(value float64) *FormImage {
	f.field.SetCropperProp("initialCoverage", value)
	return f
}
func (f *FormImage) CropperOutputType(value string) *FormImage {
	f.field.SetCropperProp("outputType", value)
	return f
}
func (f *FormImage) CropperOutputQuality(value float64) *FormImage {
	f.field.SetCropperProp("outputQuality", value)
	return f
}
func (f *FormImage) CropperTransform(rotatable, scalable, skewable, translatable bool) *FormImage {
	f.field.SetCropperProp("rotatable", rotatable)
	f.field.SetCropperProp("scalable", scalable)
	f.field.SetCropperProp("skewable", skewable)
	f.field.SetCropperProp("translatable", translatable)
	return f
}
func (f *FormImage) CropperSelection(movable, resizable, zoomable bool) *FormImage {
	f.field.SetCropperProp("movable", movable)
	f.field.SetCropperProp("resizable", resizable)
	f.field.SetCropperProp("zoomable", zoomable)
	return f
}
func (f *FormImage) VisibleWhen(field, operator string, value any) *FormImage {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormImages) Removable() *FormImages        { f.field.SetRemovable(); return f }
func (f *FormImages) UniqueName() *FormImages       { f.field.SetUniqueName(); return f }
func (f *FormImages) Required() *FormImages         { f.field.SetRequired(); return f }
func (f *FormImages) Default(value any) *FormImages { f.field.SetDefault(value); return f }
func (f *FormImages) Help(text string) *FormImages  { f.field.SetHelp(text); return f }
func (f *FormImages) Disabled() *FormImages         { f.field.SetDisabled(); return f }
func (f *FormImages) Cropper(enabled bool, aspectRatio ...float64) *FormImages {
	f.field.SetCropperEnabled(enabled)
	if len(aspectRatio) > 0 {
		f.field.SetCropperAspectRatio(aspectRatio[0])
	}
	return f
}
func (f *FormImages) CropperAspectRatio(value float64) *FormImages {
	f.field.SetCropperAspectRatio(value)
	return f
}
func (f *FormImages) CropperViewMode(value int) *FormImages {
	f.field.SetCropperViewMode(value)
	return f
}
func (f *FormImages) CropperOutput(width, height int) *FormImages {
	f.field.SetCropperOutput(width, height)
	return f
}
func (f *FormImages) CropperInitialCoverage(value float64) *FormImages {
	f.field.SetCropperProp("initialCoverage", value)
	return f
}
func (f *FormImages) CropperOutputType(value string) *FormImages {
	f.field.SetCropperProp("outputType", value)
	return f
}
func (f *FormImages) CropperOutputQuality(value float64) *FormImages {
	f.field.SetCropperProp("outputQuality", value)
	return f
}
func (f *FormImages) CropperTransform(rotatable, scalable, skewable, translatable bool) *FormImages {
	f.field.SetCropperProp("rotatable", rotatable)
	f.field.SetCropperProp("scalable", scalable)
	f.field.SetCropperProp("skewable", skewable)
	f.field.SetCropperProp("translatable", translatable)
	return f
}
func (f *FormImages) CropperSelection(movable, resizable, zoomable bool) *FormImages {
	f.field.SetCropperProp("movable", movable)
	f.field.SetCropperProp("resizable", resizable)
	f.field.SetCropperProp("zoomable", zoomable)
	return f
}
func (f *FormImages) Limit(limit int) *FormImages {
	f.field.SetLimit(limit)
	return f
}
func (f *FormImages) MaxSize(sizeMB int) *FormImages {
	if sizeMB > 0 {
		f.field.SetProp("maxSize", sizeMB)
	}
	return f
}
func (f *FormImages) ButtonText(text string) *FormImages {
	f.field.SetProp("buttonText", text)
	return f
}
func (f *FormImages) Tip(text string) *FormImages {
	f.field.SetProp("tip", text)
	return f
}
func (f *FormImages) VisibleWhen(field, operator string, value any) *FormImages {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormFile) Removable() *FormFile        { f.field.SetRemovable(); return f }
func (f *FormFile) UniqueName() *FormFile       { f.field.SetUniqueName(); return f }
func (f *FormFile) Required() *FormFile         { f.field.SetRequired(); return f }
func (f *FormFile) Default(value any) *FormFile { f.field.SetDefault(value); return f }
func (f *FormFile) Help(text string) *FormFile  { f.field.SetHelp(text); return f }
func (f *FormFile) Disabled() *FormFile         { f.field.SetDisabled(); return f }
func (f *FormFile) Accept(value string) *FormFile {
	f.field.SetProp("accept", value)
	return f
}
func (f *FormFile) MaxSize(sizeMB int) *FormFile {
	if sizeMB > 0 {
		f.field.SetProp("maxSize", sizeMB)
	}
	return f
}
func (f *FormFile) ButtonText(text string) *FormFile {
	f.field.SetProp("buttonText", text)
	return f
}
func (f *FormFile) Tip(text string) *FormFile {
	f.field.SetProp("tip", text)
	return f
}
func (f *FormFile) VisibleWhen(field, operator string, value any) *FormFile {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}

func (f *FormFiles) Removable() *FormFiles        { f.field.SetRemovable(); return f }
func (f *FormFiles) UniqueName() *FormFiles       { f.field.SetUniqueName(); return f }
func (f *FormFiles) Required() *FormFiles         { f.field.SetRequired(); return f }
func (f *FormFiles) Default(value any) *FormFiles { f.field.SetDefault(value); return f }
func (f *FormFiles) Help(text string) *FormFiles  { f.field.SetHelp(text); return f }
func (f *FormFiles) Disabled() *FormFiles         { f.field.SetDisabled(); return f }
func (f *FormFiles) Accept(value string) *FormFiles {
	f.field.SetProp("accept", value)
	return f
}
func (f *FormFiles) MaxSize(sizeMB int) *FormFiles {
	if sizeMB > 0 {
		f.field.SetProp("maxSize", sizeMB)
	}
	return f
}
func (f *FormFiles) Limit(limit int) *FormFiles {
	f.field.SetLimit(limit)
	return f
}
func (f *FormFiles) ButtonText(text string) *FormFiles {
	f.field.SetProp("buttonText", text)
	return f
}
func (f *FormFiles) Tip(text string) *FormFiles {
	f.field.SetProp("tip", text)
	return f
}
func (f *FormFiles) VisibleWhen(field, operator string, value any) *FormFiles {
	f.field.AddVisibleWhen(field, operator, value)
	return f
}
