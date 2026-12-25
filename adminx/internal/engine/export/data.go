// Package export 负责 AdminX 默认导出、自定义导出和 CSV 流式导出。
//
// 本包复用 query 与 record 的读取、筛选和字段绑定能力，不复制 CRUD 编排。
package export

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/engine/record"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// Data 按列表筛选条件生成默认导出数据。
func Data(ctx context.Context, page pageconfig.Page, req *dto.ListInput) (*dto.ExportDataOutput, error) {
	ctx = access.WithFieldAuthorization(ctx)
	sortReq, err := query.AuthorizedSort(ctx, page, req)
	if err != nil {
		return nil, err
	}
	model, _, err := query.NewListModel(ctx, page, req.TrashMode)
	if err != nil {
		return nil, err
	}
	model, err = query.ApplyFilters(ctx, model, page, page.Filter(), req)
	if err != nil {
		return nil, err
	}
	model = query.ApplySelectedIDs(model, page, req)
	model = query.ApplySelect(model, page)
	model = query.ApplySort(model, page, sortReq)

	limit := source.ConfiguredLimit(ctx, "adminx.export.maxRows", source.DefaultMaxExportRows)
	records, err := model.Limit(limit + 1).All()
	if err != nil {
		return nil, err
	}
	if len(records) > limit {
		return nil, exception.Errorf("导出数据超过 %d 条，请缩小筛选范围或使用自定义分批导出", limit)
	}
	list, err := record.NormalizeBatch(ctx, page, records, record.ExportFields(page))
	if err != nil {
		return nil, err
	}
	var configured *pageconfig.Export
	if exportPage, ok := page.(pageconfig.ExportPage); ok {
		configured = exportPage.Export()
	}
	columns := access.AuthorizedExportColumns(ctx, page, streamExportColumns(page, configured, req))
	for index, row := range list {
		projected := map[string]any{}
		for _, column := range columns {
			name := pageconfig.ClientFieldName(column.Name)
			projected[name] = row[name]
		}
		list[index] = projected
	}
	return &dto.ExportDataOutput{List: list}, nil
}

// CustomData 调用页面自定义导出处理器，或准备 CSV 流式导出。
func CustomData(ctx context.Context, page pageconfig.Page, req *dto.ListInput) (*pageconfig.ExportResult, bool, error) {
	exportPage, ok := page.(pageconfig.ExportPage)
	if !ok {
		return nil, false, nil
	}
	configured := exportPage.Export()
	if configured == nil {
		return nil, false, nil
	}
	if configured.Handler == nil {
		if configured.StreamEnabled {
			result, err := prepareStream(ctx, page, req, configured)
			return result, true, err
		}
		return nil, false, nil
	}

	ctx = access.WithFieldAuthorization(ctx)
	if err := query.CheckTrashMode(ctx, page, req.TrashMode); err != nil {
		return nil, true, err
	}
	if !access.CanRunCustomExport(ctx, page) {
		return nil, true, access.FieldForbidden()
	}
	if err := query.CheckFilterPermissions(ctx, page.Filter(), req); err != nil {
		return nil, true, err
	}
	sortReq, err := query.AuthorizedSort(ctx, page, req)
	if err != nil {
		return nil, true, err
	}
	result, err := configured.Handler(ctx, &pageconfig.ExportRequest{
		TrashMode:  req.TrashMode,
		Resource:   page.Key(),
		Filters:    req.Filters,
		IDs:        req.IDs,
		Sorts:      query.ExportSorts(sortReq),
		Permission: page.Permission(),
		Request:    ghttp.RequestFromCtx(ctx),
	})
	return result, true, err
}
