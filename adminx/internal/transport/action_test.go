package transport

import (
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func TestDuplicateActionNamesAcrossScopesAreRejected(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate action routes accepted")
		}
	}()
	validateActionRoutes([]*pageconfig.Action{
		pageconfig.NewAction("approve", "row").Scope(pageconfig.ActionScopeRow).Access(pageconfig.Permission("test:approve")),
		pageconfig.NewAction("approve", "batch").Scope(pageconfig.ActionScopeBatch).Access(pageconfig.Permission("test:batchApprove")),
	})
}
