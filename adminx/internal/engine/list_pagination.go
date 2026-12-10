package engine

import (
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"

	"github.com/gogf/gf/v2/database/gdb"
)

const deferredPageOffset = 10000

// pageOutsideTotal 使用除法防止客户端传入极大页码导致 OFFSET 溢出。
func pageOutsideTotal(page, size, total int) bool {
	return total <= 0 || page-1 > (total-1)/size
}

// 只对明确启用的单表、整数唯一 ID 排序场景使用延迟回表。
// 自定义数据范围、筛选回调及 Query 可能改变查询结构，保留原分页语义。
func useDeferredPage(page pageconfig.Page, req *ListInput, pageNum, pageSize int) bool {
	grid := page.Grid()
	if grid == nil || !grid.DeferredPageValue || pageNum-1 < (deferredPageOffset-1)/pageSize+1 {
		return false
	}
	if pageconfig.ExplicitQuery(page) != nil || pageconfig.DefaultDaoQuery(page) == nil {
		return false
	}
	if _, ok := page.(pageconfig.ScopePage); ok {
		return false
	}
	if filter := page.Filter(); filter != nil {
		if len(filter.Scopes) > 0 {
			return false
		}
		for _, field := range filter.Fields {
			if field != nil && field.ApplyFn != nil {
				return false
			}
		}
	}
	field, direction := req.SortBy, pageconfig.NormalizeSortDir(req.SortDir)
	if field == "" || direction == "" {
		field, direction = pageconfig.DefaultSort(page)
	}
	column, ok := pageconfig.SortableColumn(page, field)
	return ok && column == "id" && direction != ""
}

func readListPage(model *gdb.Model, page pageconfig.Page, req *ListInput, pageNum, pageSize, total int) (gdb.Result, error) {
	if pageOutsideTotal(pageNum, pageSize, total) {
		return gdb.Result{}, nil
	}
	if !useDeferredPage(page, req, pageNum, pageSize) {
		return model.Page(pageNum, pageSize).All()
	}
	return readDeferredPage(model, pageNum, pageSize)
}

// 第一阶段只扫描并返回目标页主键，第二阶段仅加载这一页的完整记录。
// 两次查询均继承已授权的筛选、软删除和 ID 排序，不绕过原模型。
// 并发删除/修改可能使结果少于 pageSize，与普通实时分页一样不提供快照保证。
func readDeferredPage(model *gdb.Model, pageNum, pageSize int) (gdb.Result, error) {
	keys, err := model.Clone().Fields("id").Page(pageNum, pageSize).All()
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return gdb.Result{}, nil
	}
	ids := make([]any, 0, len(keys))
	for _, key := range keys {
		ids = append(ids, key["id"].Val())
	}
	return model.Clone().WhereIn("id", ids).All()
}
