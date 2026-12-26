package form

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/happyqu/gfcraft/adminx/internal/engine/source"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

// ApplyOptimisticLocks 将表单声明的乐观锁值加入更新条件。
func ApplyOptimisticLocks(ctx context.Context, page pageconfig.Page, model *gdb.Model, data map[string]any) (*gdb.Model, error) {
	configured := page.Form()
	if configured == nil {
		return model, nil
	}
	for _, field := range configured.Fields {
		if pageconfig.IsDisplayOnlyField(field.Field) || !field.OptimisticLockValue {
			continue
		}
		value, ok := SubmittedFieldValue(ctx, field, data)
		if !ok || value == nil || gconv.String(value) == "" {
			message := field.OptimisticLockMessage
			if message == "" {
				message = fmt.Sprintf("缺少%s乐观锁值", field.Label)
			}
			return nil, exception.Error(message)
		}
		model = model.Where(pageconfig.FieldColumn(field.Field), value)
	}
	return model, nil
}

// HasOptimisticLockField 判断表单是否声明了乐观锁字段。
func HasOptimisticLockField(configured *pageconfig.Form) bool {
	if configured == nil {
		return false
	}
	for _, field := range configured.Fields {
		if field.OptimisticLockValue {
			return true
		}
	}
	return false
}

// OptimisticLockStillMatches 在 UPDATE 影响零行时复核锁值是否仅因值未变化。
func OptimisticLockStillMatches(ctx context.Context, tx gdb.TX, page pageconfig.Page, id int, data map[string]any) (bool, error) {
	model, err := source.PageModel(ctx, page)
	if err != nil {
		return false, err
	}
	model = model.TX(tx).WherePri(id)
	model, err = ApplyOptimisticLocks(ctx, page, model, data)
	if err != nil {
		return false, err
	}
	count, err := model.Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AdvanceUpdatedAtLock advances the conventional timestamp token on actual writes.
// Do not change business-state locks (for example status). A DATETIME(0) token
// must also advance for multiple saves during the same second.
func AdvanceUpdatedAtLock(configured *pageconfig.Form, row gdb.Record, data gdb.Map) error {
	if configured == nil {
		return nil
	}
	for _, field := range configured.Fields {
		if !field.OptimisticLockValue || pageconfig.FieldColumn(field.Field) != "updated_at" {
			continue
		}
		stored := row["updated_at"]
		if stored == nil || stored.IsNil() {
			return exception.Error("缺少有效的更新时间乐观锁值")
		}
		previous := gconv.Time(stored.Val())
		if previous.IsZero() {
			return exception.Error("更新时间乐观锁值不是有效时间")
		}
		next := time.Now().In(previous.Location()).Truncate(time.Second)
		if !next.After(previous) {
			next = previous.Truncate(time.Second).Add(time.Second)
		}
		data["updated_at"] = next.Format("2006-01-02 15:04:05")
		break
	}
	return nil
}
