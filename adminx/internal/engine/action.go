package engine

import (
	"context"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/utils/exception"
)

// ExecuteAction 校验提交值并执行路由绑定的操作。
func ExecuteAction(ctx context.Context, action *pageconfig.Action, request pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
	if action == nil || action.HandlerValue == nil {
		return nil, exception.Error("操作不存在")
	}
	if request.Scope != "" && action.ScopeValue != "" && request.Scope != action.ScopeValue {
		return nil, exception.Error("操作作用域不匹配")
	}
	ctx = upload.WithUploadResource(ctx, request.Resource)
	if action.FormValue != nil {
		data, err := form.PrepareStandaloneData(ctx, action.FormValue, request.Payload)
		if err != nil {
			return nil, err
		}
		request.Payload = data
	}
	request.Action = action.Name
	request.Scope = action.ScopeValue
	return action.HandlerValue(ctx, &request)
}
