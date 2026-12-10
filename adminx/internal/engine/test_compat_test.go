// 根 engine 测试保留为跨层行为回归；本文件集中声明测试侧别名，避免测试
// fixture 因生产包拆分而重复实现同一套断言辅助。
package engine

import (
	"github.com/happyqu/gfcraft/adminx/internal/engine/export"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/engine/record"
	"github.com/happyqu/gfcraft/adminx/internal/engine/relation"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

var (
	clientFormData         = form.ClientFormData
	normalizeSubmittedData = form.NormalizeSubmittedData
	allowedFormData        = form.AllowedFormData
	validateFormData       = form.ValidateFormData
	validateFormFields     = form.ValidateFormFields
	runSubmittedHook       = form.RunSubmittedHook
	runSavingHook          = form.RunSavingHook
	mergeFormResults       = form.MergeFormResults
	applyOptimisticLocks   = form.ApplyOptimisticLocks
	cleanNestedObject      = form.CleanNestedObject
	cleanNestedValue       = form.CleanNestedValue

	pageModel    = source.PageModel
	boundedLimit = source.BoundedLimit

	queryModel   = query.NewModel
	applyFilters = query.ApplyFilters
	applySort    = query.ApplySort
	optionLimit  = query.OptionLimit

	loadBelongsTo   = record.LoadBelongsTo
	normalizeRecord = record.NormalizeRecord

	saveHasMany        = relation.SaveHasMany
	saveHasOne         = relation.SaveHasOne
	relationForeignKey = relation.ForeignKey

	streamExportColumns   = export.StreamExportColumns
	streamCursorDirection = export.StreamCursorDirection
	writeStreamCSV        = export.WriteStreamCSV

	inlineFormField = pageconfig.InlineFormField
)

const (
	defaultMaxExportRows         = source.DefaultMaxExportRows
	defaultMaxOptionLimit        = source.DefaultMaxOptionLimit
	defaultSearchableOptionLimit = query.DefaultSearchableOptionLimit
)
