package pageconfig

import (
	"fmt"
	"strings"
)

// ValidateActionRoutes 拒绝非法或重复的 Action 路由名。
// 全局操作和页面操作共享相同的路由名称校验。
func ValidateActionRoutes(actions []*Action) error {
	seen := make(map[string]struct{}, len(actions))
	for _, action := range actions {
		if action == nil || strings.TrimSpace(action.Name) == "" || strings.ContainsAny(action.Name, "/{}:*?#\\") {
			return fmt.Errorf("adminx: invalid action route name")
		}
		if _, ok := seen[action.Name]; ok {
			return fmt.Errorf("adminx: duplicate action route: %s", action.Name)
		}
		seen[action.Name] = struct{}{}
	}
	return nil
}
