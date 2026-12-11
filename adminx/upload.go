package adminx

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/upload"
)

type (
	DeleteUploadReq = upload.DeleteUploadReq
	DeleteUploadRes = upload.DeleteUploadRes
)

func WithUploadResource(ctx context.Context, resource string) context.Context {
	return upload.WithUploadResource(ctx, resource)
}

func UploadForResource(request *ghttp.Request, resource string) (*upload.UploadRes, error) {
	return upload.UploadForResource(request, resource)
}

// DeleteUpload 供业务服务清理文件。调用方须完成记录鉴权并确认文件已无引用。
func DeleteUpload(ctx context.Context, req *DeleteUploadReq) (*DeleteUploadRes, error) {
	return upload.DeleteUpload(ctx, req)
}

func SaveUploadBase64(ctx context.Context, kind, name, value string) (string, error) {
	return upload.SaveUploadBase64(ctx, kind, name, value)
}

func SaveUploadFile(ctx context.Context, kind string, file *ghttp.UploadFile) (string, error) {
	return upload.SaveUploadFile(ctx, kind, file)
}

func NormalizeUploadRef(ctx context.Context, value any) (any, error) {
	return upload.NormalizeUploadRef(ctx, value)
}
