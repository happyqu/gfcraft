// Package access 在接口鉴权之外检查用户管理与授权操作的权限边界。
package access

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

func CurrentUserID(ctx context.Context) (int, error) {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0, exception.Error("未登录", 401)
	}
	id := r.Session.MustGet("userId").Int()
	if id <= 0 {
		return 0, exception.Error("未登录", 401)
	}
	return id, nil
}

func ActorPermissions(ctx context.Context) ([]string, error) {
	id, err := CurrentUserID(ctx)
	if err != nil {
		return nil, err
	}
	return coreCasbin.EffectivePermissionsFor(ctx, coreCasbin.AdminSubject(id))
}

// CheckOperation 在取得权限写锁后重新检查敏感操作本身的权限与账号状态。
// 路由中间件的在线缓存鉴权只是第一道检查，不能替代事务内的授权判断。
func CheckOperation(ctx context.Context, permissions ...string) error {
	if !coreCasbin.InTransaction(ctx) {
		return fmt.Errorf("sensitive admin operation requires a permission transaction")
	}
	id, err := CurrentUserID(ctx)
	if err != nil {
		return err
	}
	var actor *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).Fields("id", "password").Where("id", id).Where("status", 1).Scan(&actor); err != nil {
		return err
	}
	if actor == nil || g.RequestFromCtx(ctx).Session.MustGet("passwordVersion").String() != hashutil.SHA256(actor.Password) {
		return exception.Error("账号状态或密码已变化，请重新登录", 401)
	}
	grants, err := coreCasbin.EffectivePermissionsFor(ctx, coreCasbin.AdminSubject(id))
	if err != nil {
		return err
	}
	if !coreCasbin.CoversPermissions(grants, permissions) {
		return exception.Error("无权限执行该操作", 403)
	}
	return nil
}

// CheckPermissions 禁止管理超出自身权限范围的对象或授予更高权限。
func CheckPermissions(ctx context.Context, requested []string) error {
	grants, err := ActorPermissions(ctx)
	if err != nil {
		return err
	}
	if coreCasbin.HasAdminAll(grants) {
		return nil
	}
	if !coreCasbin.CoversPermissions(grants, requested) {
		return exception.Error("不能管理或授予超出自身范围的权限", 403)
	}
	return nil
}

func CheckRole(ctx context.Context, roleCode string) error {
	if !strings.HasPrefix(roleCode, "admin:") {
		return exception.Error("角色编码必须使用完整的 admin: 编码")
	}
	permissions, err := coreCasbin.Permissions(ctx, roleCode)
	if err != nil {
		return err
	}
	if roleCode == "admin:administrator" {
		permissions = append(permissions, "admin:*")
	}
	return CheckPermissions(ctx, permissions)
}

func CheckUser(ctx context.Context, userID int) error {
	var user *entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where("id", userID).Scan(&user); err != nil {
		return err
	}
	if user == nil {
		return exception.Error("用户不存在")
	}
	var roles []*entity.SysRole
	if err := dao.SysRole.Ctx(ctx).WhereIn("id", dao.SysUserRole.Ctx(ctx).Fields("role_id").Where("user_id", userID)).Scan(&roles); err != nil {
		return err
	}
	for _, role := range roles {
		if err := CheckRole(ctx, role.Code); err != nil {
			return err
		}
	}
	permissions, err := coreCasbin.PermissionsFor(ctx, coreCasbin.AdminSubject(userID))
	if err != nil {
		return err
	}
	return CheckPermissions(ctx, permissions)
}

// CheckRoles 检查角色是否存在、是否启用，以及是否超出操作者的授权范围。
func CheckRoles(ctx context.Context, roleIDs []int, currentUserID ...int) error {
	if len(roleIDs) == 0 {
		return nil
	}
	var roles []*entity.SysRole
	if err := dao.SysRole.Ctx(ctx).WhereIn("id", roleIDs).Scan(&roles); err != nil {
		return err
	}
	if len(roles) != len(roleIDs) {
		return exception.Error("存在无效角色")
	}
	// 修改用户资料时允许保留已绑定的禁用角色，但不能新增此类绑定。
	existing := make(map[int]bool)
	if len(currentUserID) > 0 {
		ids, err := dao.SysUserRole.Ctx(ctx).Where("user_id", currentUserID[0]).Array("role_id")
		if err != nil {
			return err
		}
		for _, id := range ids {
			existing[id.Int()] = true
		}
	}
	for _, role := range roles {
		if role.Status != 1 && !existing[role.Id] {
			return exception.Error("不能分配已禁用的角色")
		}
		if err := CheckRole(ctx, role.Code); err != nil {
			return err
		}
	}
	return nil
}

const AdminPermissionPattern = `^admin:[^,\s]+$`

var adminPermissionPattern = regexp.MustCompile(AdminPermissionPattern)

// NormalizePermissions 将后台授权限定在后台业务范围内。
// 接口只接受完整的后台权限码，不转换其他格式。
func NormalizePermissions(permissions []string) ([]string, error) {
	result := make([]string, 0, len(permissions))
	seen := make(map[string]bool)
	for _, permission := range permissions {
		if !adminPermissionPattern.MatchString(permission) {
			return nil, exception.Error("存在无效权限")
		}
		if !seen[permission] {
			seen[permission] = true
			result = append(result, permission)
		}
	}
	return result, nil
}
