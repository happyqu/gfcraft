package access

import "context"

// WithTestAuthorizer 仅用于外部测试注入确定的权限和角色判定。
func WithTestAuthorizer(ctx context.Context, can func(string) bool, hasAnyRole func([]string) bool) context.Context {
	return context.WithValue(ctx, fieldAuthorizationKey{}, fieldAuthorizer{can: can, hasAnyRole: hasAnyRole})
}
