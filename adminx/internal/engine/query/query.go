// Package query 负责 AdminX 的读取查询构建、排序、筛选和动态选项。
//
// 本包只处理读取侧能力，不执行写操作，也不承载 CRUD 事务编排。
package query

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/schema"
	"github.com/happyqu/gfcraft/utils/exception"

	"github.com/gogf/gf/v2/database/gdb"
)

// NewModel 构建页面的读取模型，并应用 Query 别名、Join 和数据范围。
func NewModel(ctx context.Context, page pageconfig.Page) (*gdb.Model, error) {
	configured := pageconfig.ConfiguredQuery(page)
	resolved := pageconfig.ResolveQuerySource(page, configured)
	model, err := source.Model(ctx, page, resolved.DAO, resolved.TableOverride, resolved.Group)
	if err != nil {
		return nil, err
	}
	return applyReadScope(ctx, page, configured, resolved, model)
}

func applyReadScope(ctx context.Context, page pageconfig.Page, configured *pageconfig.Query, resolved pageconfig.QuerySource, model *gdb.Model) (*gdb.Model, error) {
	model = applySource(model, configured)
	if configured != nil && configured.UsingValue != nil {
		var err error
		model, err = configured.UsingValue(ctx, model)
		if err != nil {
			return nil, err
		}
		if model == nil {
			return nil, exception.Error("自定义查询回调未返回查询模型")
		}
		model = model.Ctx(ctx)
	}
	scope := pageconfig.ModelScope{Table: resolved.TableName(page), Operation: pageconfig.ModelRead}
	if configured != nil {
		scope.Alias = configured.AliasValue
	}
	return source.ApplyScope(ctx, page, scope, model)
}

func applySource(model *gdb.Model, configured *pageconfig.Query) *gdb.Model {
	if configured == nil {
		return model
	}
	if configured.AliasValue != "" {
		model = model.As(configured.AliasValue)
	}
	for _, join := range configured.JoinValues {
		switch join.Type {
		case "left":
			model = model.LeftJoin(join.Table, join.On)
		}
	}
	return model
}

// ApplySelect 应用页面显式选择列；Join 未声明列时只返回主表字段。
func ApplySelect(model *gdb.Model, page pageconfig.Page) *gdb.Model {
	configured := pageconfig.ConfiguredQuery(page)
	if configured == nil {
		return model
	}
	if len(configured.SelectValues) > 0 {
		fields := make([]any, 0, len(configured.SelectValues))
		for _, field := range configured.SelectValues {
			fields = append(fields, field)
		}
		return model.Fields(fields...)
	}
	if len(configured.JoinValues) > 0 {
		return model.Fields(pageconfig.QueryMainColumnName(page, "*"))
	}
	return model
}

// ApplySelectedIDs 应用选中行导出的主键限制。
func ApplySelectedIDs(model *gdb.Model, page pageconfig.Page, req *dto.ListInput) *gdb.Model {
	if req == nil || len(req.IDs) == 0 {
		return model
	}
	return model.Where(pageconfig.QueryMainColumnName(page, "id"), req.IDs)
}

// ApplySort 应用请求排序；未声明或不允许时回退到页面默认排序。
func ApplySort(model *gdb.Model, page pageconfig.Page, req *dto.ListInput) *gdb.Model {
	fieldName := req.SortBy
	direction := pageconfig.NormalizeSortDir(req.SortDir)
	if fieldName == "" || direction == "" {
		fieldName, direction = pageconfig.DefaultSort(page)
	}
	if fieldName == "" || direction == "" {
		return model
	}

	column, ok := pageconfig.SortableColumn(page, fieldName)
	if !ok {
		return model
	}
	if direction == "asc" {
		return model.OrderAsc(column)
	}
	return model.OrderDesc(column)
}

// AuthorizedSort 校验排序字段权限，并在默认排序不可见时回退到 id。
func AuthorizedSort(ctx context.Context, page pageconfig.Page, req *dto.ListInput) (*dto.ListInput, error) {
	fields := access.PagePermissionFields(page)
	if !access.QueryFieldVisible(ctx, fields, req.SortBy) {
		return nil, access.FieldForbidden()
	}
	if req.SortBy == "" || pageconfig.NormalizeSortDir(req.SortDir) == "" {
		name, _ := pageconfig.DefaultSort(page)
		if !access.QueryFieldVisible(ctx, fields, name) {
			safe := *req
			safe.SortBy, safe.SortDir = "id", "asc"
			return &safe, nil
		}
	}
	return req, nil
}

// ExportSorts 将请求排序转换为导出处理器可使用的声明。
func ExportSorts(req *dto.ListInput) []pageconfig.Sort {
	if req == nil || req.SortBy == "" || pageconfig.NormalizeSortDir(req.SortDir) == "" {
		return nil
	}
	return []pageconfig.Sort{{
		Field:     req.SortBy,
		Direction: pageconfig.NormalizeSortDir(req.SortDir),
	}}
}

// RenderedGridSections 是动态表头表尾的渲染结果。
type RenderedGridSections struct {
	Header *schema.GridSectionSchema
	Footer *schema.GridSectionSchema
}

// RenderSections 渲染 Grid 声明的表头和表尾。
func RenderSections(ctx context.Context, page pageconfig.Page, model *gdb.Model) (*RenderedGridSections, error) {
	grid := page.Grid()
	if grid == nil {
		return &RenderedGridSections{}, nil
	}
	header, err := renderSection(ctx, grid.HeaderValue, model)
	if err != nil {
		return nil, err
	}
	footer, err := renderSection(ctx, grid.FooterValue, model)
	if err != nil {
		return nil, err
	}
	return &RenderedGridSections{Header: header, Footer: footer}, nil
}

func renderSection(ctx context.Context, section *pageconfig.GridSection, model *gdb.Model) (*schema.GridSectionSchema, error) {
	if section == nil {
		return nil, nil
	}
	content := section.Content
	if section.Handler != nil {
		var err error
		content, err = section.Handler(ctx, model.Clone())
		if err != nil {
			return nil, err
		}
	}
	return &schema.GridSectionSchema{
		Content: content,
		Html:    section.Html,
	}, nil
}
