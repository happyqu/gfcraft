package access_test

import (
	"context"
	"testing"

	"github.com/happyqu/gfcraft/adminx/internal/access"
	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
)

func TestActionAllowedUsesDefaultPermission(t *testing.T) {
	action := pageconfig.GlobalAction("syncMenu", "同步菜单")
	ctx := access.WithTestAuthorizer(context.Background(), func(permission string) bool {
		return permission == pageconfig.GlobalActionPermissionPrefix+":syncMenu"
	}, nil)
	if !access.ActionAllowed(ctx, action, pageconfig.GlobalActionPermissionPrefix) {
		t.Fatal("global action should use its default action permission")
	}
}
