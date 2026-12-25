package export

import (
	"context"
	"database/sql"
	"encoding/csv"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/dto"
	"github.com/happyqu/gfcraft/adminx/internal/engine/query"
	"github.com/happyqu/gfcraft/adminx/internal/engine/record"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

const defaultExportBatchSize = 1000
const defaultMaxStreamRows = 1000000

var activeStreamExports atomic.Int64

func tryAcquireStreamSlot(limit int) (func(), error) {
	if activeStreamExports.Add(1) > int64(limit) {
		activeStreamExports.Add(-1)
		return nil, exception.Error("导出任务繁忙，请稍后重试")
	}
	var once sync.Once
	return func() {
		once.Do(func() { activeStreamExports.Add(-1) })
	}, nil
}

// 只接受简单的单表 SELECT；复杂查询回退到同一快照内的分页读取。
var streamCursorSQL = regexp.MustCompile("(?is)^SELECT \\* FROM [\\w`\".]+(?: AS [\\w`\"]+)?(?: WHERE .*)? ORDER BY ([\\w`\"., ]+) LIMIT (?:0,)?1$")

func streamCursorDirection(ctx context.Context, model *gdb.Model, idColumn string) (string, error) {
	var statement string
	_, err := model.Clone().Ctx(ctx).Page(1, 1).Hook(gdb.HookHandler{
		Select: func(_ context.Context, input *gdb.HookSelectInput) (gdb.Result, error) {
			statement = input.Sql
			return nil, nil
		},
	}).All()
	if err != nil {
		return "", err
	}
	upper := strings.ToUpper(statement)
	for _, clause := range []string{" GROUP BY ", " HAVING ", " UNION ", " JOIN "} {
		if strings.Contains(upper, clause) {
			return "", nil
		}
	}
	match := streamCursorSQL.FindStringSubmatch(statement)
	if match == nil {
		return "", nil
	}
	unquote := strings.NewReplacer("`", "", "\"", "")
	direction := ""
	for _, term := range strings.Split(match[1], ",") {
		parts := strings.Fields(term)
		if len(parts) < 1 || len(parts) > 2 || !strings.EqualFold(unquote.Replace(parts[0]), unquote.Replace(idColumn)) {
			return "", nil
		}
		dir := "asc"
		if len(parts) == 2 {
			dir = strings.ToLower(parts[1])
			if dir != "asc" && dir != "desc" {
				return "", nil
			}
		}
		// ORDER BY 的第一项优先；同一唯一主键的后续排序项无效。
		// 继续检查其余排序项，复杂排序仍使用普通分页。
		if direction == "" {
			direction = dir
		}
	}
	return direction, nil
}

// StreamCursorDirection 判断导出模型能否采用主键游标分批。
func StreamCursorDirection(ctx context.Context, model *gdb.Model, idColumn string) (string, error) {
	return streamCursorDirection(ctx, model, idColumn)
}

func streamExportColumns(page pageconfig.Page, configured *pageconfig.Export, req *dto.ListInput) []*pageconfig.ExportColumn {
	blocked := map[string]bool{}
	if grid := page.Grid(); grid != nil {
		for _, column := range grid.Columns {
			if !column.ExportableValue {
				blocked[pageconfig.ClientFieldName(column.Name)] = true
			}
		}
	}
	if configured != nil && len(configured.Columns) > 0 {
		var columns []*pageconfig.ExportColumn
		for _, column := range configured.Columns {
			if !blocked[pageconfig.ClientFieldName(column.Name)] {
				columns = append(columns, column)
			}
		}
		return columns
	}
	var columns []*pageconfig.ExportColumn
	selected := map[string]bool{}
	if req != nil {
		for _, name := range req.Columns {
			if name != "" {
				selected[name] = true
			}
		}
	}
	if grid := page.Grid(); grid != nil {
		for _, column := range grid.Columns {
			if blocked[pageconfig.ClientFieldName(column.Name)] ||
				(len(selected) == 0 && column.HiddenValue) ||
				(len(selected) > 0 && !selected[pageconfig.ClientFieldName(column.Name)]) {
				continue
			}
			columns = append(columns, &pageconfig.ExportColumn{Field: column.Field})
		}
	}
	return columns
}

// StreamExportColumns 返回经过页面隐藏和导出开关裁剪的导出列。
func StreamExportColumns(page pageconfig.Page, configured *pageconfig.Export, req *dto.ListInput) []*pageconfig.ExportColumn {
	return streamExportColumns(page, configured, req)
}

func prepareStream(ctx context.Context, page pageconfig.Page, req *dto.ListInput, configured *pageconfig.Export) (*pageconfig.ExportResult, error) {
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
	model = model.OrderAsc(pageconfig.QueryMainColumnName(page, "id"))
	columns := access.AuthorizedExportColumns(ctx, page, streamExportColumns(page, configured, req))
	if len(columns) == 0 {
		return nil, exception.Error("未配置导出列")
	}
	// 从生成临时文件到下载结束占用一个槽位，限制快照和临时文件数量。
	release, err := tryAcquireStreamSlot(source.ConfiguredLimit(ctx, "adminx.export.maxConcurrentStreams", 2))
	if err != nil {
		return nil, err
	}
	handedOff := false
	defer func() {
		if !handedOff {
			release()
		}
	}()
	file, err := os.CreateTemp("", "adminx-export-*.csv")
	if err != nil {
		return nil, err
	}
	remove := func() {
		defer release()
		_ = os.Remove(file.Name())
	}
	size := source.BoundedLimit(configured.BatchSizeValue, defaultExportBatchSize, source.ConfiguredLimit(ctx, "adminx.export.maxBatchSize", 5000))
	limit := source.ConfiguredLimit(ctx, "adminx.export.maxStreamRows", defaultMaxStreamRows)
	options := gdb.DefaultTxOptions()
	options.Propagation = gdb.PropagationRequiresNew
	options.Isolation, options.ReadOnly = sql.LevelRepeatableRead, true
	err = model.TransactionWithOptions(ctx, options, func(ctx context.Context, tx gdb.TX) error {
		return writeStreamCSV(ctx, file, page, req, columns, model.TX(tx), size, limit)
	})
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		remove()
		return nil, err
	}
	filename := configured.FilenameValue
	if filename == "" {
		filename = page.Title()
	}
	if filename == "" {
		filename = "export"
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".csv") {
		filename += ".csv"
	}
	handedOff = true
	return &pageconfig.ExportResult{Filename: filename, ContentType: "text/csv; charset=utf-8", Path: file.Name(), Cleanup: remove}, nil
}

func writeStreamCSV(ctx context.Context, output io.Writer, page pageconfig.Page, req *dto.ListInput, columns []*pageconfig.ExportColumn, model *gdb.Model, batchSize, maxRows int) error {
	if _, err := io.WriteString(output, "\ufeff"); err != nil {
		return err
	}
	writer := csv.NewWriter(output)
	headers := make([]string, len(columns))
	for index, column := range columns {
		headers[index] = column.Label
	}
	if err := writer.Write(headers); err != nil {
		return err
	}

	idColumn := pageconfig.QueryMainColumnName(page, "id")
	direction, err := streamCursorDirection(ctx, model, idColumn)
	if err != nil {
		return err
	}
	cursor := direction != ""
	var lastID any
	written := 0
	fields := record.ExportFields(page)
	for number := 1; ; number++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch := model.Clone()
		if cursor {
			batch = batch.Limit(batchSize)
			if lastID != nil {
				if direction == "desc" {
					batch = batch.WhereLT(idColumn, lastID)
				} else {
					batch = batch.WhereGT(idColumn, lastID)
				}
			}
		} else {
			batch = batch.Page(number, batchSize)
		}
		records, err := batch.All()
		if err != nil {
			return err
		}
		if written+len(records) > maxRows {
			return exception.Errorf("分批导出超过 %d 条，请缩小筛选范围", maxRows)
		}
		rows, err := record.NormalizeBatch(ctx, page, records, fields)
		if err != nil {
			return err
		}
		for _, row := range rows {
			values := make([]string, len(columns))
			for index, column := range columns {
				value := row[pageconfig.ClientFieldName(column.Name)]
				for _, option := range column.Options {
					if gconv.String(option.Value) == gconv.String(value) {
						value = option.Label
						break
					}
				}
				values[index] = streamCSVValue(value)
			}
			if err := writer.Write(values); err != nil {
				return err
			}
		}
		written += len(records)
		writer.Flush()
		if err := writer.Error(); err != nil {
			return err
		}
		if len(records) < batchSize {
			return nil
		}
		if cursor {
			value, ok := records[len(records)-1]["id"]
			if !ok || value.IsNil() {
				return exception.Error("游标导出需要主表id")
			}
			lastID = value.Val()
		}
	}
}

// WriteStreamCSV 按游标或分页将记录写入 CSV。
func WriteStreamCSV(ctx context.Context, output io.Writer, page pageconfig.Page, req *dto.ListInput, columns []*pageconfig.ExportColumn, model *gdb.Model, batchSize, maxRows int) error {
	return writeStreamCSV(ctx, output, page, req, columns, model, batchSize, maxRows)
}

func streamCSVValue(value any) string {
	text := gconv.String(value)
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		if _, err := strconv.ParseFloat(text, 64); err != nil {
			return "'" + text
		}
	}
	return text
}
