package adminx_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/happyqu/gfcraft/adminx"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

type extensionTestPage struct{}

var (
	_ pageconfig.ScopePage  = extensionTestPage{}
	_ pageconfig.ExportPage = extensionTestPage{}
)

func (extensionTestPage) Scope(_ context.Context, scope adminx.ModelScope, model *gdb.Model) (*gdb.Model, error) {
	switch scope.Operation {
	case adminx.ModelRead, adminx.ModelWrite:
		return model.Where("tenant_id", 7), nil
	default:
		return model, nil
	}
}

func (extensionTestPage) Export() *adminx.Export {
	return adminx.NewExport().Using(func(_ context.Context, req *adminx.ExportRequest) (*adminx.ExportResult, error) {
		return &adminx.ExportResult{Filename: req.Resource + ".csv", Reader: strings.NewReader("id\n1\n")}, nil
	})
}

func TestExternalExportHandlerContract(t *testing.T) {
	page := extensionTestPage{}
	result, err := page.Export().Handler(context.Background(), &adminx.ExportRequest{Resource: "orders"})
	if err != nil || result == nil || result.Filename != "orders.csv" {
		t.Fatalf("export result = %#v, error = %v", result, err)
	}
}
