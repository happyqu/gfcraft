package pageconfig

import (
	"context"
	"io"

	"github.com/gogf/gf/v2/net/ghttp"
)

type Export struct {
	Enabled           bool
	FilenameValue     string
	Columns           []*ExportColumn
	Handler           ExportHandler
	SelectedRowsValue *bool
	StreamEnabled     bool
	BatchSizeValue    int
}

func NewExport() *Export {
	return &Export{}
}

func (e *Export) Enable() *Export {
	e.Enabled = true
	return e
}

// Stream uses bounded batches to build a CSV file, then streams that file to the
// client. File preparation finishes before HTTP headers are sent.
func (e *Export) Stream(batchSize ...int) *Export {
	e.Enabled, e.StreamEnabled = true, true
	if len(batchSize) > 0 && batchSize[0] > 0 {
		e.BatchSizeValue = batchSize[0]
	}
	return e
}

func (e *Export) Filename(filename string) *Export {
	e.FilenameValue = filename
	return e
}

func (e *Export) Column(name string, label ...string) *ExportColumn {
	column := &ExportColumn{Field: newField(name, label...)}
	e.Columns = append(e.Columns, column)
	return column
}

func (e *Export) Using(handler ExportHandler) *Export {
	e.Handler = handler
	e.Enabled = true
	return e
}

// SelectedRows controls whether the frontend shows the built-in "export selected rows" action.
func (e *Export) SelectedRows(enabled ...bool) *Export {
	value := actionEnabled(enabled)
	e.SelectedRowsValue = &value
	return e
}

// Selection is an alias of SelectedRows.
func (e *Export) Selection(enabled ...bool) *Export {
	return e.SelectedRows(enabled...)
}

type ExportColumn struct {
	Field
}

func (c *ExportColumn) Using(options Options) *ExportColumn {
	c.setOptions(options)
	return c
}

type ExportRequest struct {
	TrashMode  string
	Resource   string
	Filters    map[string]any
	IDs        []int
	Sorts      []Sort
	Permission string
	Request    *ghttp.Request
}

type ExportResult struct {
	Filename    string
	ContentType string
	Reader      io.Reader
	Path        string
	// Cleanup runs after the HTTP response, including failed/cancelled transfers.
	Cleanup func()
}

type ExportHandler func(ctx context.Context, req *ExportRequest) (*ExportResult, error)

type Sort struct {
	Field     string
	Direction string
}
