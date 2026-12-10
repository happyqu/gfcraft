package form

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

func pageHooks(page pageconfig.Page) *pageconfig.Hooks {
	hookPage, ok := page.(pageconfig.HookPage)
	if !ok {
		return nil
	}
	return hookPage.Hooks()
}

// RunSubmittedHook 在字段清洗后、校验前执行提交 Hook。
func RunSubmittedHook(ctx context.Context, tx gdb.TX, page pageconfig.Page, data pageconfig.FormData) error {
	hooks := pageHooks(page)
	if hooks == nil || hooks.SubmittedHook == nil {
		return nil
	}
	return hooks.SubmittedHook(ctx, tx, data)
}

// RunSavingHook 在写主表前执行保存 Hook。
func RunSavingHook(ctx context.Context, tx gdb.TX, page pageconfig.Page, data pageconfig.FormData) (*pageconfig.FormResult, error) {
	hooks := pageHooks(page)
	if hooks == nil || hooks.SavingHook == nil {
		return nil, nil
	}
	result, err := hooks.SavingHook(ctx, tx, data)
	if err != nil {
		return nil, err
	}
	if result != nil && result.Error != "" {
		return nil, exception.Error(result.Error)
	}
	return result, nil
}

// RunSavedHook 在主表写入后、事务提交前执行保存完成 Hook。
func RunSavedHook(ctx context.Context, tx gdb.TX, page pageconfig.Page, data pageconfig.ModelData) (*pageconfig.FormResult, error) {
	hooks := pageHooks(page)
	if hooks == nil || hooks.SavedHook == nil {
		return nil, nil
	}
	result, err := hooks.SavedHook(ctx, tx, data)
	if err != nil {
		return nil, err
	}
	if result != nil && result.Error != "" {
		return nil, exception.Error(result.Error)
	}
	return result, nil
}

// RunCommittedHook 在事务提交成功后执行提交完成 Hook。
func RunCommittedHook(ctx context.Context, page pageconfig.Page, data pageconfig.ModelData) (*pageconfig.FormResult, error) {
	hooks := pageHooks(page)
	if hooks == nil || hooks.CommittedHook == nil {
		return nil, nil
	}
	result, err := hooks.CommittedHook(ctx, nil, data)
	if err != nil {
		return nil, err
	}
	if result != nil && result.Error != "" {
		return nil, exception.Error(result.Error)
	}
	return result, nil
}

// RunDeletingHook 在删除记录前执行 Hook。
func RunDeletingHook(ctx context.Context, tx gdb.TX, page pageconfig.Page, id int) error {
	hooks := pageHooks(page)
	if hooks == nil || hooks.DeletingHook == nil {
		return nil
	}
	return hooks.DeletingHook(ctx, tx, id)
}

// RunDeletedHook 在删除记录后、事务提交前执行 Hook。
func RunDeletedHook(ctx context.Context, tx gdb.TX, page pageconfig.Page, id int) error {
	hooks := pageHooks(page)
	if hooks == nil || hooks.DeletedHook == nil {
		return nil
	}
	return hooks.DeletedHook(ctx, tx, id)
}

// MergeFormResults 按 Hook 顺序合并非空表单结果。
func MergeFormResults(results ...*pageconfig.FormResult) *pageconfig.FormResult {
	var merged *pageconfig.FormResult
	for _, result := range results {
		if result == nil {
			continue
		}
		if merged == nil {
			merged = &pageconfig.FormResult{}
		}
		if result.Message != "" {
			merged.Message = result.Message
		}
		if result.Error != "" {
			merged.Error = result.Error
		}
		if result.Redirect != "" {
			merged.Redirect = result.Redirect
		}
		if result.RefreshGrid != nil {
			merged.RefreshGrid = result.RefreshGrid
		}
		if result.RefreshRow != nil {
			merged.RefreshRow = result.RefreshRow
		}
		if result.CloseModal != nil {
			merged.CloseModal = result.CloseModal
		}
	}
	return merged
}
