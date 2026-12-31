package engine

import (
	"context"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/engine/form"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/adminx/internal/upload"
	"github.com/happyqu/gfcraft/utils/exception"
)

// ExecuteAction 校验提交值并执行路由绑定的操作。
func ExecuteAction(ctx context.Context, action *pageconfig.Action, request pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
	return ExecutePageAction(ctx, nil, action, request)
}

// ExecutePageAction preflights scoped row/batch targets before running the handler.
func ExecutePageAction(ctx context.Context, page pageconfig.Page, action *pageconfig.Action, request pageconfig.ActionRequest) (*pageconfig.ActionResult, error) {
	if action == nil || action.HandlerValue == nil {
		return nil, exception.Error("操作不存在")
	}
	if request.Scope != "" && action.ScopeValue != "" && request.Scope != action.ScopeValue {
		return nil, exception.Error("操作作用域不匹配")
	}
	if err := checkActionRecords(ctx, page, action.ScopeValue, request); err != nil {
		return nil, err
	}
	ctx = upload.WithUploadResource(ctx, request.Resource)
	if action.FormValue != nil {
		ctx = access.WithFieldAuthorization(ctx)
		data, err := form.PrepareStandaloneData(ctx, action.FormValue, request.Payload)
		if err != nil {
			return nil, err
		}
		request.Payload = data
	} else if err := access.CheckFieldNames(request.Payload); err != nil {
		return nil, err
	}
	request.Action = action.Name
	request.Scope = action.ScopeValue
	return action.HandlerValue(ctx, &request)
}

// checkActionRecords does not replace atomic checks inside the business handler.
func checkActionRecords(ctx context.Context, page pageconfig.Page, scope string, request pageconfig.ActionRequest) error {
	if page == nil {
		return nil
	}
	if _, scoped := page.(pageconfig.ScopePage); !scoped {
		if grid := page.Grid(); grid == nil || !grid.TrashEnabled {
			return nil
		}
	}
	var ids []int
	switch scope {
	case pageconfig.ActionScopeRow:
		if request.ID <= 0 || len(request.IDs) != 0 {
			return exception.Error("缺少有效记录ID或操作参数不匹配")
		}
		ids = []int{request.ID}
	case pageconfig.ActionScopeBatch:
		if request.ID != 0 || len(request.IDs) == 0 {
			return exception.Error("缺少有效记录ID或操作参数不匹配")
		}
		ids = request.IDs
	default:
		return nil
	}
	unique := make(map[int]bool, len(ids))
	targets := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return exception.Error("缺少有效记录ID")
		}
		if !unique[id] {
			unique[id] = true
			targets = append(targets, id)
		}
	}
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return err
	}
	records, err := model.Clone().Fields("id").WherePri(targets).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		if id, ok := record["id"]; ok {
			delete(unique, id.Int())
		}
	}
	if len(unique) != 0 {
		return exception.Error("记录不存在或无权操作", 403)
	}
	return nil
}
