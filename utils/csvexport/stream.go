package csvexport

import (
	"context"
	"encoding/csv"

	"github.com/gogf/gf/v2/net/ghttp"
)

type streamOptions struct {
	FlushEvery int
}

// StreamOption 定义流式导出选项。
type StreamOption func(*streamOptions)

// WithFlushEvery 设置每写入多少行后刷新一次响应到客户端。
func WithFlushEvery(rowCount int) StreamOption {
	return func(options *streamOptions) {
		if rowCount > 0 {
			options.FlushEvery = rowCount
		}
	}
}

// StreamWriter 是结构化数据的 CSV 流式写入器。
type StreamWriter[T any] struct {
	rows    *RowsStreamWriter
	columns []Column[T]
}

// NewStreamWriter 创建结构化数据的 CSV 流式写入器。
//
// 使用示例：
//
//	writer, err := csvexport.NewStreamWriter(ctx, "会员资料.csv", columns, csvexport.WithFlushEvery(1000))
//	if err != nil {
//		return nil, err
//	}
//	for page := 1; ; page++ {
//		var list []*entity.MemberUserInfo
//		err := dao.MemberUserInfo.Ctx(ctx).Page(page, 1000).Scan(&list)
//		if err != nil {
//			return nil, err
//		}
//		for _, item := range list {
//			if err := writer.Write(item); err != nil {
//				return nil, err
//			}
//		}
//		if len(list) < 1000 {
//			break
//		}
//	}
//	return nil, writer.Close()
func NewStreamWriter[T any](ctx context.Context, filename string, columns []Column[T], opts ...StreamOption) (*StreamWriter[T], error) {
	headers := make([]string, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, column.Header)
	}

	rows, err := NewRowsStreamWriter(ctx, filename, headers, opts...)
	if err != nil {
		return nil, err
	}

	return &StreamWriter[T]{
		rows:    rows,
		columns: columns,
	}, nil
}

// Write 写入一条结构化数据。
func (w *StreamWriter[T]) Write(item T) error {
	return w.rows.Write(buildRow(item, w.columns))
}

// Close 刷新剩余内容并结束当前 HTTP 响应。
func (w *StreamWriter[T]) Close() error {
	return w.rows.Close()
}

// RowsStreamWriter 是原始 CSV 行的流式写入器。
type RowsStreamWriter struct {
	r       *ghttp.Request
	writer  *csv.Writer
	options streamOptions
	written int
	closed  bool
}

// NewRowsStreamWriter 创建原始 CSV 行的流式写入器。
//
// 使用示例：
//
//	writer, err := csvexport.NewRowsStreamWriter(ctx, "用户.csv", []string{"ID", "名称"})
//	if err != nil {
//		return nil, err
//	}
//	if err := writer.Write([]string{"1", "张三"}); err != nil {
//		return nil, err
//	}
//	if err := writer.Write([]string{"2", "李四"}); err != nil {
//		return nil, err
//	}
//	return nil, writer.Close()
func NewRowsStreamWriter(ctx context.Context, filename string, headers []string, opts ...StreamOption) (*RowsStreamWriter, error) {
	options := defaultStreamOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	r, writer, err := newWriter(ctx, filename)
	if err != nil {
		return nil, err
	}

	if len(headers) > 0 {
		if err := writer.Write(headers); err != nil {
			return nil, err
		}
	}

	return &RowsStreamWriter{
		r:       r,
		writer:  writer,
		options: options,
	}, nil
}

// Write 写入一行原始 CSV 数据。
func (w *RowsStreamWriter) Write(row []string) error {
	if err := w.writer.Write(row); err != nil {
		return err
	}
	w.written++
	if w.written%w.options.FlushEvery != 0 {
		return nil
	}
	w.writer.Flush()
	return w.writer.Error()
}

// Close 刷新剩余内容并结束当前 HTTP 响应。
func (w *RowsStreamWriter) Close() error {
	if w.closed {
		return nil
	}
	w.writer.Flush()
	if err := w.writer.Error(); err != nil {
		return err
	}
	w.closed = true
	w.r.Exit()
	return nil
}

func defaultStreamOptions() streamOptions {
	return streamOptions{FlushEvery: 1000}
}
