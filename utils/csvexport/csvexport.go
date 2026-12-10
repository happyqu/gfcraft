package csvexport

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/happyqu/gfcraft/utils/exception"
)

// Column 定义 CSV 导出列，以及如何从一条数据中取出该列的值。
type Column[T any] struct {
	Header string
	Value  func(T) string
}

// Write 将完整列表一次性写入当前 HTTP 响应，并触发浏览器下载 CSV 文件。
//
// 使用示例：
//
//	columns := []csvexport.Column[*entity.MemberUserInfo]{
//		{Header: "ID", Value: func(item *entity.MemberUserInfo) string { return gconv.String(item.Id) }},
//		{Header: "客编", Value: func(item *entity.MemberUserInfo) string { return item.Pin }},
//		{Header: "昵称", Value: func(item *entity.MemberUserInfo) string { return item.Nickname }},
//	}
//	var list []*entity.MemberUserInfo
//	if err := dao.MemberUserInfo.Ctx(ctx).Scan(&list); err != nil {
//		return nil, err
//	}
//	return nil, csvexport.Write(ctx, "会员资料.csv", columns, list)
func Write[T any](ctx context.Context, filename string, columns []Column[T], list []T) error {
	headers := make([]string, 0, len(columns))
	rows := make([][]string, 0, len(list))

	for _, column := range columns {
		headers = append(headers, column.Header)
	}

	for _, item := range list {
		rows = append(rows, buildRow(item, columns))
	}

	return WriteRows(ctx, filename, headers, rows)
}

// WriteRows 将已组装好的 CSV 行一次性写入当前 HTTP 响应，并触发浏览器下载 CSV 文件。
//
// 使用示例：
//
//	headers := []string{"ID", "名称"}
//	rows := [][]string{{"1", "张三"}, {"2", "李四"}}
//	return nil, csvexport.WriteRows(ctx, "用户.csv", headers, rows)
func WriteRows(ctx context.Context, filename string, headers []string, rows [][]string) error {
	r, writer, err := newWriter(ctx, filename)
	if err != nil {
		return err
	}

	if len(headers) > 0 {
		if err := writer.Write(headers); err != nil {
			return err
		}
	}
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}

	r.Exit()
	return nil
}

func buildRow[T any](item T, columns []Column[T]) []string {
	row := make([]string, 0, len(columns))
	for _, column := range columns {
		if column.Value == nil {
			row = append(row, "")
			continue
		}
		row = append(row, column.Value(item))
	}
	return row
}

func newWriter(ctx context.Context, filename string) (*ghttp.Request, *csv.Writer, error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, nil, exception.Error("无法获取请求对象")
	}

	r.Response.Header().Set("Content-Type", "text/csv; charset=utf-8")
	r.Response.Header().Set("Content-Disposition", contentDisposition(filename))
	r.Response.Header().Set("Cache-Control", "no-store")

	_, _ = r.Response.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	return r, csv.NewWriter(r.Response.Writer), nil
}

func contentDisposition(filename string) string {
	filename = normalizeFilename(filename)
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, asciiFilename(filename), url.PathEscape(filename))
}

func normalizeFilename(filename string) string {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = fmt.Sprintf("export_%s", time.Now().Format("20060102150405"))
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".csv") {
		filename += ".csv"
	}
	return filename
}

func asciiFilename(filename string) string {
	var builder strings.Builder
	for _, item := range filename {
		if item >= 32 && item <= 126 && item != '"' && item != '\\' {
			builder.WriteRune(item)
			continue
		}
		builder.WriteByte('_')
	}
	return builder.String()
}
