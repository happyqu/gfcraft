package menu

import (
	"context"
	"math"
	"slices"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/utils/exception"
)

const nullMenuOrder = int64(math.MinInt32) - 1

type menuOrder struct {
	id     int
	number int64
}

// Reorder 调整同一父级内的菜单顺序。
func Reorder(ctx context.Context, req *v1.MenuReorderReq) (*v1.MenuReorderRes, error) {
	if req.Id == req.TargetId {
		return nil, exception.Error("请选择其他同级菜单作为排序目标")
	}

	cols := dao.SysMenu.Columns()
	err := dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		query := dao.SysMenu.Ctx(ctx).TX(tx)
		if req.ParentId == 0 {
			// 历史数据中的空父级也按根菜单处理。
			query = query.Where("("+cols.ParentId+" = ? OR "+cols.ParentId+" IS NULL)", 0)
		} else {
			query = query.Where(cols.ParentId, req.ParentId)
		}

		// 锁住同组菜单，校验归属与写入排序值在同一事务内完成。
		records, err := query.Fields(cols.Id, cols.OrderNum).
			OrderDesc(cols.OrderNum).OrderAsc(cols.Id).LockUpdate().All()
		if err != nil {
			return err
		}
		siblings := make([]menuOrder, 0, len(records))
		var floor int64
		for _, record := range records {
			order := record[cols.OrderNum]
			number := nullMenuOrder
			if !order.IsNil() {
				number = order.Int64()
				floor = min(floor, number)
			}
			siblings = append(siblings, menuOrder{id: record[cols.Id].Int(), number: number})
		}

		from := slices.IndexFunc(siblings, func(menu menuOrder) bool { return menu.id == req.Id })
		to := slices.IndexFunc(siblings, func(menu menuOrder) bool { return menu.id == req.TargetId })
		if from < 0 || to < 0 {
			return exception.Error("菜单已变更，请刷新后在同一父级内重新排序")
		}
		if from < to {
			to--
		}
		if req.Position == "after" {
			to++
		}
		if from == to {
			return nil
		}

		moved := siblings[from]
		siblings = slices.Insert(slices.Delete(siblings, from, from+1), to, moved)
		changes, ok := planMenuOrderChanges(siblings, to, floor)
		if !ok {
			return exception.Error("当前菜单排序值没有可用空间")
		}
		for _, change := range changes {
			if _, err := dao.SysMenu.Ctx(ctx).TX(tx).Where(cols.Id, change.id).
				Data(do.SysMenu{OrderNum: change.number}).Update(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.MenuReorderRes{}, nil
}

// 排序值相同时按 ID 升序，逆 ID 相邻的两行至少要相差 1。
func menuOrderGap(before, after menuOrder) int64 {
	if before.id > after.id {
		return 1
	}
	return 0
}

func planMenuOrderChanges(siblings []menuOrder, index int, floor int64) ([]menuOrder, bool) {
	moved := siblings[index]
	lower, upper := floor, int64(math.MaxInt32)
	if index+1 < len(siblings) {
		next := siblings[index+1]
		lower = max(lower, next.number+menuOrderGap(moved, next))
	}
	if index > 0 {
		prev := siblings[index-1]
		upper = min(upper, prev.number-menuOrderGap(prev, moved))
	}

	// 有可用排序值时只改被拖动的行，保留其他菜单的配置。
	if lower <= upper {
		number := min(max(moved.number, lower), upper)
		if number == moved.number {
			return nil, true
		}
		return []menuOrder{{id: moved.id, number: number}}, true
	}

	// 并列或相邻值没有空位时，比较向前抬高与向后降低的影响范围。
	raised, raiseOK := shiftMenuOrders(siblings, index, -1, lower, floor)
	lowered, lowerOK := shiftMenuOrders(siblings, index, 1, upper, floor)
	if raiseOK && (!lowerOK || len(raised) <= len(lowered)) {
		return raised, true
	}
	return lowered, lowerOK
}

func shiftMenuOrders(siblings []menuOrder, index, step int, number, floor int64) ([]menuOrder, bool) {
	var changes []menuOrder
	for i := index; i >= 0 && i < len(siblings); i += step {
		menu := siblings[i]
		if i != index {
			adjacent := siblings[i-step]
			if step < 0 {
				number += menuOrderGap(menu, adjacent)
				if menu.number >= number {
					break
				}
			} else {
				number -= menuOrderGap(adjacent, menu)
				if menu.number <= number {
					break
				}
			}
		}
		if number < floor || number > math.MaxInt32 {
			return nil, false
		}
		if menu.number != number {
			changes = append(changes, menuOrder{id: menu.id, number: number})
		}
	}
	return changes, true
}
