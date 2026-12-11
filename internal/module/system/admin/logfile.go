package admin

import (
	"context"
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/module/system/admin/rbac"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/logfile"
	"github.com/happyqu/gfcraft/utils/exception"
)

func RegisterLogFiles(root *ghttp.RouterGroup) {
	root.Middleware(func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-store")
		r.Middleware.Next()
	})
	rbac.Resource(root, "/", "sys:runtimeLog", func(r *rbac.ResourceRouter) {
		r.Query("/list", handler.WrapEmpty(listLogFiles))
		r.Query("/read", handler.Wrap(readLogFile))
	})
}

func listLogFiles(ctx context.Context) (*logfile.Listing, error) {
	directory, err := logfile.Directory(ctx)
	if err != nil {
		return nil, err
	}
	return logfile.List(directory)
}

type logFileRequest struct {
	Name   string `json:"name"`
	Before string `json:"before"`
}

func readLogFile(ctx context.Context, req *logFileRequest) (*logfile.Page, error) {
	var before *int64
	if req.Before != "" {
		offset, err := strconv.ParseInt(req.Before, 10, 64)
		if err != nil {
			return nil, exception.Error("日志读取位置无效", 400)
		}
		before = &offset
	}
	directory, err := logfile.Directory(ctx)
	if err != nil {
		return nil, err
	}
	return logfile.Read(directory, req.Name, before)
}
