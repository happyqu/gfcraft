package engine

import (
	"context"
	"errors"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	schemaadmin "github.com/happyqu/gfcraft/adminx/internal/schema"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

type hookTestPage struct {
	testPage
	hooks *pageconfig.Hooks
}

type snakeHookPage struct {
	testPage
	hooks *pageconfig.Hooks
}

type lockTestPage struct {
	testPage
}

func (p *hookTestPage) Hooks() *pageconfig.Hooks {
	return p.hooks
}

func (p *snakeHookPage) Hooks() *pageconfig.Hooks {
	return p.hooks
}

func (p *hookTestPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称")
	form.Text("remark", "备注")
	form.Ignore("remark")
	return form
}

func (p *snakeHookPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Number("max_runtime_seconds", "最长运行时间")
	return form
}

func (p *lockTestPage) Form() *pageconfig.Form {
	form := pageconfig.NewForm()
	form.Text("name", "名称").UniqueValue()
	form.Hidden("updated_at", "更新时间").OptimisticLock()
	return form
}

func TestSavingHookCanReadCustomFieldAndMutateSubmitData(t *testing.T) {
	page := &hookTestPage{
		hooks: pageconfig.NewHooks().Saving(func(ctx context.Context, tx gdb.TX, data pageconfig.FormData) (*pageconfig.FormResult, error) {
			if data.String("remark") != "自定义参数" {
				t.Fatalf("remark = %q, want 自定义参数", data.String("remark"))
			}
			data.Set("name", data.String("remark"))
			return &pageconfig.FormResult{Message: "自定义处理成功", RefreshGrid: pageconfig.Bool(true)}, nil
		}),
	}

	submitted := pageconfig.FormData{"name": "原始名称", "remark": "自定义参数"}
	result, err := runSavingHook(context.Background(), nil, page, submitted)
	if err != nil {
		t.Fatalf("runSavingHook() error = %v", err)
	}
	if result == nil || result.Message != "自定义处理成功" || result.RefreshGrid == nil || !*result.RefreshGrid {
		t.Fatalf("result = %#v, want custom success result", result)
	}

	data, err := allowedFormData(context.Background(), page, map[string]any(submitted))
	if err != nil {
		t.Fatalf("allowedFormData() error = %v", err)
	}
	if data["name"] != "自定义参数" {
		t.Fatalf("name = %v, want 自定义参数", data["name"])
	}
	if _, ok := data["remark"]; ok {
		t.Fatal("remark should still be ignored after hook")
	}
}

func TestSubmittedDataKeepsSingleBusinessFieldBeforeHook(t *testing.T) {
	page := &snakeHookPage{
		hooks: pageconfig.NewHooks().Submitted(func(ctx context.Context, tx gdb.TX, data pageconfig.FormData) error {
			if data.Int("max_runtime_seconds") != 120 {
				t.Fatalf("max_runtime_seconds = %d, want 120", data.Int("max_runtime_seconds"))
			}
			return nil
		}),
	}

	submitted := pageconfig.FormData{"max_runtime_seconds": float64(120)}
	normalizeSubmittedData(context.Background(), page, submitted)
	if len(submitted) != 1 {
		t.Fatalf("unexpected aliases: %#v", submitted)
	}
	if err := runSubmittedHook(context.Background(), nil, page, submitted); err != nil {
		t.Fatalf("runSubmittedHook() error = %v", err)
	}
}

func TestRowIntConvertsCommonSubmittedNumberTypes(t *testing.T) {
	row := pageconfig.Row{
		"float":  float64(120),
		"string": "8",
	}

	if row.Int("float") != 120 {
		t.Fatalf("float = %d, want 120", row.Int("float"))
	}
	if row.Int("string") != 8 {
		t.Fatalf("string = %d, want 8", row.Int("string"))
	}
}

func TestAllowedFormDataSkipsOptimisticLockFields(t *testing.T) {
	page := &lockTestPage{}
	data, err := allowedFormData(context.Background(), page, map[string]any{
		"name":      "测试",
		"updated_at": "2026-06-01 10:00:00",
	})
	if err != nil {
		t.Fatalf("allowedFormData() error = %v", err)
	}
	if data["name"] != "测试" {
		t.Fatalf("name = %v, want 测试", data["name"])
	}
	if _, ok := data["updated_at"]; ok {
		t.Fatal("updated_at should be used as optimistic lock only")
	}
}

func TestFormMediaUniqueNameDoesNotEnableUniqueValue(t *testing.T) {
	form := pageconfig.NewForm()
	form.Image("avatar", "头像").UniqueName()
	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 1 {
		t.Fatalf("fields length = %d, want 1", len(schema.Fields))
	}
	if !schema.Fields[0].UniqueName {
		t.Fatal("UniqueName should stay enabled")
	}
	if schema.Fields[0].UniqueValue {
		t.Fatal("UniqueName should not enable UniqueValue")
	}
}

func TestFormImagesSchema(t *testing.T) {
	form := pageconfig.NewForm()
	form.Images("gallery", "图集").
		Limit(6).
		Cropper(true, 16.0/9.0).
		CropperViewMode(2).
		CropperOutput(1200, 675).
		CropperInitialCoverage(0.9).
		CropperOutputType("image/jpeg").
		CropperOutputQuality(0.92).
		Removable().
		UniqueName()
	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields) != 1 {
		t.Fatalf("fields length = %d, want 1", len(schema.Fields))
	}
	field := schema.Fields[0]
	if field.Type != pageconfig.FormFieldImages {
		t.Fatalf("field type = %q, want %q", field.Type, pageconfig.FormFieldImages)
	}
	if field.Props["multiple"] != true {
		t.Fatalf("multiple prop = %#v, want true", field.Props["multiple"])
	}
	if field.Props["limit"] != 6 {
		t.Fatalf("limit prop = %#v, want 6", field.Props["limit"])
	}
	cropper, ok := field.Props["cropper"].(map[string]any)
	if !ok {
		t.Fatalf("cropper prop = %#v, want map", field.Props["cropper"])
	}
	if cropper["enabled"] != true {
		t.Fatalf("cropper enabled = %#v, want true", cropper["enabled"])
	}
	if cropper["aspectRatio"] != 16.0/9.0 {
		t.Fatalf("cropper aspectRatio = %#v, want %v", cropper["aspectRatio"], 16.0/9.0)
	}
	if cropper["viewMode"] != 2 {
		t.Fatalf("cropper viewMode = %#v, want 2", cropper["viewMode"])
	}
	if cropper["outputWidth"] != 1200 || cropper["outputHeight"] != 675 {
		t.Fatalf("cropper output = %#v/%#v, want 1200/675", cropper["outputWidth"], cropper["outputHeight"])
	}
	if cropper["initialCoverage"] != 0.9 {
		t.Fatalf("cropper initialCoverage = %#v, want 0.9", cropper["initialCoverage"])
	}
	if cropper["outputType"] != "image/jpeg" {
		t.Fatalf("cropper outputType = %#v, want image/jpeg", cropper["outputType"])
	}
	if !field.Removable || !field.UniqueName {
		t.Fatalf("media flags = removable:%v uniqueName:%v, want true/true", field.Removable, field.UniqueName)
	}
	if field.UniqueValue {
		t.Fatal("UniqueName should not enable UniqueValue")
	}
}

func TestFormUniqueValueAndOptimisticLockSchema(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("code", "编码").UniqueValue()
	form.Hidden("updated_at", "更新时间").OptimisticLock()
	schema := schemaadmin.BuildFormSchema(form)
	if !schema.Fields[0].UniqueValue {
		t.Fatal("UniqueValue should be serialized")
	}
	if !schema.Fields[1].OptimisticLock {
		t.Fatal("OptimisticLock should be serialized")
	}
}

func TestFormRegexRulesSerializeAndValidate(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("password", "密码").
		Required().
		Regex(`[A-Z]`, "至少包含一个大写字母").
		Regex(`\d`, "至少包含一个数字")

	schema := schemaadmin.BuildFormSchema(form)
	if len(schema.Fields[0].Rules) != 2 {
		t.Fatalf("rules length = %d, want 2", len(schema.Fields[0].Rules))
	}
	if err := validateFormData(context.Background(), nil, form, map[string]any{"password": "abc"}, 0); err == nil || err.Error() != "至少包含一个大写字母" {
		t.Fatalf("validate uppercase error = %v, want uppercase message", err)
	}
	if err := validateFormData(context.Background(), nil, form, map[string]any{"password": "Abc"}, 0); err == nil || err.Error() != "至少包含一个数字" {
		t.Fatalf("validate digit error = %v, want digit message", err)
	}
	if err := validateFormData(context.Background(), nil, form, map[string]any{"password": "Abc1"}, 0); err != nil {
		t.Fatalf("validateFormData() error = %v", err)
	}
}

func TestFormRequiredAndValidator(t *testing.T) {
	form := pageconfig.NewForm()
	form.Text("name", "名称").Required()
	form.Number("start", "开始")
	form.Number("end", "结束")
	form.Validator(func(ctx context.Context, data pageconfig.FormData) error {
		if data.Int("start") > data.Int("end") {
			return errors.New("开始值不能大于结束值")
		}
		return nil
	})

	if err := validateFormData(context.Background(), nil, form, map[string]any{"name": ""}, 0); err == nil || err.Error() != "名称不能为空" {
		t.Fatalf("required error = %v, want 名称不能为空", err)
	}
	if err := validateFormData(context.Background(), nil, form, map[string]any{"name": "测试", "start": 2, "end": 1}, 0); err == nil || err.Error() != "开始值不能大于结束值" {
		t.Fatalf("validator error = %v, want cross-field message", err)
	}
}
