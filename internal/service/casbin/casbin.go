package casbin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/dao"
)

var (
	casbinEnforcer *casbin.SyncedEnforcer
	casbinMu       sync.Mutex

	policyVersionMu        sync.Mutex
	localPolicyVersion     string
	lastPolicyVersionCheck time.Time
	policyLoadErr          error
	policyReloadMu         sync.Mutex
	policyCheckMu          sync.Mutex
	lastPolicyFullReload   time.Time
)

const policyVersionKey = "casbin:policy:version"
const adminBusiness = "admin"

type ScopeValue struct {
	business string
}

// GetEnforcer 获取 Casbin Enforcer 实例(单例)
func GetEnforcer(ctx context.Context) (*casbin.SyncedEnforcer, error) {
	if state, ok := ctx.Value(policyTransactionKey{}).(*policyTransaction); ok {
		return state.enforcer, nil
	}
	casbinMu.Lock()
	defer casbinMu.Unlock()

	if casbinEnforcer != nil {
		return casbinEnforcer, nil
	}

	adapter := &goFrameAdapter{context: context.Background(), effective: true}
	enforcer, err := casbin.NewSyncedEnforcer("manifest/casbin/model.conf", adapter)
	if err != nil {
		return nil, err
	}
	enforcer.AddFunction("permissionMatch", permissionMatch)

	if err = enforcer.LoadPolicy(); err != nil {
		return nil, err
	}

	if enforcer.GetRoleManager() == nil {
		return nil, fmt.Errorf("casbin role manager is not initialized")
	}

	casbinEnforcer = enforcer
	return casbinEnforcer, nil
}

// Subject 为业务用户生成全局唯一的权限主体。
func Subject(business string, userId any) string {
	business = strings.TrimSpace(business)
	if business == "" || userId == nil {
		return ""
	}
	return fmt.Sprintf("%s:user:%v", business, userId)
}

// Scope 创建业务权限范围，业务内可使用短角色名和短权限码。
func Scope(business string) ScopeValue {
	return ScopeValue{business: strings.TrimSpace(business)}
}

// AdminScope 返回内置后台用户系统的权限范围。
func AdminScope() ScopeValue {
	return Scope(adminBusiness)
}

// AdminSubject 返回内置后台用户的权限主体。
func AdminSubject(userId int) string {
	return AdminScope().Subject(userId)
}

func userKey(userId int) string {
	return AdminSubject(userId)
}

func normalizeSubject(subject string) string {
	return strings.TrimSpace(subject)
}

func (s ScopeValue) Business() string {
	return s.business
}

func (s ScopeValue) Subject(userId any) string {
	return Subject(s.business, userId)
}

func (s ScopeValue) Role(roleCode string) string {
	return s.prefix(roleCode)
}

func (s ScopeValue) Roles(roleCodes ...string) []string {
	result := make([]string, 0, len(roleCodes))
	for _, roleCode := range roleCodes {
		role := s.Role(roleCode)
		if role == "" {
			continue
		}
		result = append(result, role)
	}
	return result
}

func (s ScopeValue) Perm(permission string) string {
	return s.prefix(permission)
}

func (s ScopeValue) Perms(permissions ...string) []string {
	result := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		perm := s.Perm(permission)
		if perm == "" {
			continue
		}
		result = append(result, perm)
	}
	return result
}

func (s ScopeValue) Resource(resource string) string {
	return s.Perm(resource)
}

func (s ScopeValue) Permission(resource, action string) string {
	return s.Perm(Permission(resource, action))
}

func (s ScopeValue) All() string {
	if s.business == "" {
		return "*"
	}
	return s.business + ":*"
}

func (s ScopeValue) SetRoles(ctx context.Context, subject string, roleCodes ...string) error {
	return SetRoles(ctx, subject, s.Roles(roleCodes...)...)
}

func (s ScopeValue) AddRoles(ctx context.Context, subject string, roleCodes ...string) error {
	return AddRoles(ctx, subject, s.Roles(roleCodes...)...)
}

func (s ScopeValue) HasRole(ctx context.Context, subject, roleCode string) (bool, error) {
	return HasRole(ctx, subject, s.Role(roleCode))
}

func (s ScopeValue) HasAnyRole(ctx context.Context, subject string, roleCodes ...string) (bool, error) {
	return HasAnyRole(ctx, subject, s.Roles(roleCodes...)...)
}

func (s ScopeValue) HasAllRoles(ctx context.Context, subject string, roleCodes ...string) (bool, error) {
	return HasAllRoles(ctx, subject, s.Roles(roleCodes...)...)
}

func (s ScopeValue) SetPermissions(ctx context.Context, roleCode string, permissions ...string) error {
	return SetPermissions(ctx, s.Role(roleCode), s.Perms(permissions...)...)
}

func (s ScopeValue) AddPermission(ctx context.Context, roleCode, permission string) error {
	return AddPermission(ctx, s.Role(roleCode), s.Perm(permission))
}

func (s ScopeValue) Can(ctx context.Context, subject, permission string) (bool, error) {
	return Can(ctx, subject, s.Perm(permission))
}

func (s ScopeValue) prefix(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "*" || s.business == "" {
		return value
	}
	if value == s.business || strings.HasPrefix(value, s.business+":") {
		return value
	}
	return s.business + ":" + value
}

func roleKey(roleCode string) string {
	roleCode = strings.TrimSpace(roleCode)
	if strings.HasPrefix(roleCode, "role:") {
		return roleCode
	}
	return fmt.Sprintf("role:%s", roleCode)
}

func roleCodeFromKey(role string) string {
	return strings.TrimPrefix(role, "role:")
}

// Permission 根据资源和操作生成权限码。
func Permission(resource, action string) string {
	resource = strings.TrimSpace(resource)
	action = strings.TrimSpace(action)
	if resource == "" {
		return action
	}
	if action == "" {
		return resource
	}
	return resource + ":" + action
}

func ReloadPolicy(ctx context.Context) error {
	if ctx.Value(policyTransactionKey{}) != nil {
		return nil
	}
	if err := reloadLocalPolicy(ctx); err != nil {
		return err
	}
	bumpPolicyVersion(ctx)
	return nil
}

// PublishPolicyVersion 在事务提交后通知运行中的实例刷新权限。
// 短时部署进程也可直接发布通知，无需初始化权限执行器。
func PublishPolicyVersion(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	bumpPolicyVersion(ctx)
}

func reloadLocalPolicy(ctx context.Context) (err error) {
	policyReloadMu.Lock()
	defer policyReloadMu.Unlock()
	// 刷新期间阻断后续鉴权，失败后也不能继续使用旧策略。
	policyVersionMu.Lock()
	policyLoadErr = fmt.Errorf("权限策略正在刷新")
	policyVersionMu.Unlock()
	defer func() {
		policyVersionMu.Lock()
		policyLoadErr = err
		if err == nil {
			lastPolicyFullReload = time.Now()
		}
		policyVersionMu.Unlock()
	}()
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	return enforcer.LoadPolicy()
}

func ensureFreshPolicy(ctx context.Context) error {
	if ctx.Value(policyTransactionKey{}) != nil {
		return nil
	}
	interval := policyVersionCheckInterval(ctx)
	policyVersionMu.Lock()
	fresh := policyLoadErr == nil && time.Since(lastPolicyVersionCheck) < interval &&
		time.Since(lastPolicyFullReload) < 30*time.Second
	policyVersionMu.Unlock()
	if fresh {
		return nil
	}
	unlock, err := lockPolicyCheck(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	policyVersionMu.Lock()
	retry := policyLoadErr != nil
	fullReload := time.Since(lastPolicyFullReload) >= 30*time.Second
	recent := time.Since(lastPolicyVersionCheck) < interval
	policyVersionMu.Unlock()
	if !retry && !fullReload && recent {
		return nil
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	version := remotePolicyVersion(checkCtx)
	cancel()
	policyVersionMu.Lock()
	unchanged := version != "" && version == localPolicyVersion
	policyVersionMu.Unlock()
	// Redis 不可用时从数据库重载，周期性重载兜底通知遗漏。
	if retry || fullReload || !unchanged {
		if err := reloadLocalPolicy(ctx); err != nil {
			return err
		}
	}
	policyVersionMu.Lock()
	localPolicyVersion = version
	lastPolicyVersionCheck = time.Now()
	policyVersionMu.Unlock()
	return nil
}

// lockPolicyCheck 合并并发策略检查。
// 普通请求等待本次刷新完成后再鉴权；事务内不能持数据库锁等待，直接快速失败。
func lockPolicyCheck(ctx context.Context) (func(), error) {
	if gdb.TXFromCtx(ctx, dao.CasbinRule.Group()) != nil {
		if !policyCheckMu.TryLock() {
			return nil, fmt.Errorf("权限策略正在检查，请稍后重试")
		}
	} else {
		policyCheckMu.Lock()
	}
	if err := ctx.Err(); err != nil {
		policyCheckMu.Unlock()
		return nil, err
	}
	return policyCheckMu.Unlock, nil
}

func bumpPolicyVersion(ctx context.Context) {
	version := fmt.Sprintf("%d", time.Now().UnixNano())
	policyVersionMu.Lock()
	// 通知只表示数据库已提交；不能把尚未加载的版本标记为本地已加载。
	localPolicyVersion = ""
	lastPolicyVersionCheck = time.Time{}
	policyVersionMu.Unlock()

	group := g.Cfg().MustGet(ctx, "casbin.redisGroup", "cache").String()
	if _, err := g.Redis(group).Do(ctx, "SET", appconfig.RedisKey(ctx, policyVersionKey), version); err != nil {
		g.Log().Warningf(ctx, "casbin policy version publish failed: %v", err)
	}
}

func remotePolicyVersion(ctx context.Context) string {
	group := g.Cfg().MustGet(ctx, "casbin.redisGroup", "cache").String()
	value, err := g.Redis(group).Do(ctx, "GET", appconfig.RedisKey(ctx, policyVersionKey))
	if err != nil || value.IsNil() {
		if err != nil {
			g.Log().Debugf(ctx, "casbin policy version check failed: %v", err)
		}
		return ""
	}
	return value.String()
}

func policyVersionCheckInterval(ctx context.Context) time.Duration {
	seconds := g.Cfg().MustGet(ctx, "casbin.policyVersionCheckInterval", 2).Int()
	if seconds <= 0 {
		seconds = 2
	}
	return time.Duration(seconds) * time.Second
}

// SetRoles 替换主体的全部角色。
func SetRoles(ctx context.Context, subject string, roleCodes ...string) error {
	return SetRolesForSubject(ctx, subject, roleCodes)
}

// AddRoles 在保留已有角色的基础上追加主体角色。
func AddRoles(ctx context.Context, subject string, roleCodes ...string) error {
	return AddRolesForSubject(ctx, subject, roleCodes)
}

// RemoveRole 删除主体的指定角色。
func RemoveRole(ctx context.Context, subject, roleCode string) error {
	return DeleteRoleForSubject(ctx, subject, roleCode)
}

// ClearRoles 清空主体的全部角色。
func ClearRoles(ctx context.Context, subject string) error {
	return DeleteRolesForSubject(ctx, subject)
}

// Roles 返回主体的角色编码，不包含内部存储前缀。
func Roles(ctx context.Context, subject string) ([]string, error) {
	return GetRoleCodesForSubject(ctx, subject)
}

// HasRole 判断主体是否拥有指定角色。
func HasRole(ctx context.Context, subject, roleCode string) (bool, error) {
	return HasRoleForSubject(ctx, subject, roleCode)
}

// HasAnyRole 判断主体是否拥有至少一个指定角色。
func HasAnyRole(ctx context.Context, subject string, roleCodes ...string) (bool, error) {
	return HasAnyRoleForSubject(ctx, subject, roleCodes)
}

// HasAllRoles 判断主体是否拥有全部指定角色。
func HasAllRoles(ctx context.Context, subject string, roleCodes ...string) (bool, error) {
	return HasAllRolesForSubject(ctx, subject, roleCodes)
}

// SetPermissions 替换角色的全部权限。
func SetPermissions(ctx context.Context, roleCode string, permissions ...string) error {
	return BatchAddPermissionsForRole(ctx, roleCode, permissions)
}

// AddPermission 为角色追加指定权限。
func AddPermission(ctx context.Context, roleCode, permission string) error {
	return AddPermissionForRole(ctx, roleCode, permission)
}

// RemovePermission 移除角色的指定权限。
func RemovePermission(ctx context.Context, roleCode, permission string) error {
	return DeletePermissionForRole(ctx, roleCode, permission)
}

// ClearPermissions 清空角色的全部权限。
func ClearPermissions(ctx context.Context, roleCode string) error {
	return DeletePermissionsForRole(ctx, roleCode)
}

// Permissions 返回角色的全部已保存权限。
func Permissions(ctx context.Context, roleCode string) ([]string, error) {
	return GetPermissionsForRole(ctx, roleCode)
}

// PermissionsFor 返回主体通过角色继承的有效权限。
func PermissionsFor(ctx context.Context, subject string) ([]string, error) {
	return GetPermissionsForSubject(ctx, subject)
}

// SubjectsForRole 返回绑定指定角色的主体。
func SubjectsForRole(ctx context.Context, roleCode string) ([]string, error) {
	return GetUsersForRole(ctx, roleCode)
}

// Can 判断主体是否拥有指定权限。
func Can(ctx context.Context, subject, permission string) (bool, error) {
	return EnforcePermissionForSubject(ctx, subject, permission)
}

// DeleteSubject 删除直接绑定到主体的角色和权限。
func DeleteSubject(ctx context.Context, subject string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeleteSubject(ctx, subject) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}

	subject = normalizeSubject(subject)
	if subject == "" {
		return nil
	}
	if _, err = enforcer.DeleteRolesForUser(subject); err != nil {
		return err
	}

	if _, err = enforcer.DeletePermissionsForUser(subject); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// AddRoleForUser 为用户添加角色
func AddRoleForUser(ctx context.Context, userId int, roleCode string) error {
	return AddRoleForSubject(ctx, userKey(userId), roleCode)
}

// AddRoleForSubject 为主体添加角色。subject 可由业务自定义，例如 admin:user:1、member:user:1。
func AddRoleForSubject(ctx context.Context, subject, roleCode string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return AddRoleForSubject(ctx, subject, roleCode) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	subject = normalizeSubject(subject)
	if subject == "" || roleCode == "" {
		return nil
	}

	if _, err = enforcer.AddRoleForUser(subject, roleKey(roleCode)); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// AddRolesForUser 批量为用户追加角色，不清空已有角色。
func AddRolesForUser(ctx context.Context, userId int, roleCodes []string) error {
	return AddRolesForSubject(ctx, userKey(userId), roleCodes)
}

// AddRolesForSubject 批量为主体追加角色，不清空已有角色。
func AddRolesForSubject(ctx context.Context, subject string, roleCodes []string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return AddRolesForSubject(ctx, subject, roleCodes) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	subject = normalizeSubject(subject)
	if subject == "" {
		return nil
	}

	changed := false
	seen := make(map[string]struct{}, len(roleCodes))
	for _, roleCode := range roleCodes {
		if roleCode == "" {
			continue
		}
		role := roleKey(roleCode)
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}

		added, err := enforcer.AddRoleForUser(subject, role)
		if err != nil {
			return err
		}
		changed = changed || added
	}
	if !changed {
		return nil
	}
	return ReloadPolicy(ctx)
}

// DeleteRoleForUser 删除用户的角色
func DeleteRoleForUser(ctx context.Context, userId int, roleCode string) error {
	return DeleteRoleForSubject(ctx, userKey(userId), roleCode)
}

// DeleteRoleForSubject 删除主体的角色。
func DeleteRoleForSubject(ctx context.Context, subject, roleCode string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeleteRoleForSubject(ctx, subject, roleCode) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	subject = normalizeSubject(subject)
	if subject == "" || roleCode == "" {
		return nil
	}

	if _, err = enforcer.DeleteRoleForUser(subject, roleKey(roleCode)); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// DeleteRolesForUser 删除用户的所有角色
func DeleteRolesForUser(ctx context.Context, userId int) error {
	return DeleteRolesForSubject(ctx, userKey(userId))
}

// DeleteRolesForSubject 删除主体的所有角色。
func DeleteRolesForSubject(ctx context.Context, subject string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeleteRolesForSubject(ctx, subject) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	subject = normalizeSubject(subject)
	if subject == "" {
		return nil
	}

	if _, err = enforcer.DeleteRolesForUser(subject); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// GetRolesForUser 获取用户的所有角色
func GetRolesForUser(ctx context.Context, userId int) ([]string, error) {
	return GetRolesForSubject(ctx, userKey(userId))
}

// GetRolesForSubject 获取主体的所有角色，返回值包含 role: 前缀。
func GetRolesForSubject(ctx context.Context, subject string) ([]string, error) {
	if err := ensureFreshPolicy(ctx); err != nil {
		return nil, err
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return nil, err
	}
	subject = normalizeSubject(subject)
	if subject == "" {
		return []string{}, nil
	}

	return enforcer.GetRolesForUser(subject)
}

// GetRoleCodesForUser 获取用户的所有角色编码，不包含 role: 前缀。
func GetRoleCodesForUser(ctx context.Context, userId int) ([]string, error) {
	return GetRoleCodesForSubject(ctx, userKey(userId))
}

// GetRoleCodesForSubject 获取主体的所有角色编码，不包含 role: 前缀。
func GetRoleCodesForSubject(ctx context.Context, subject string) ([]string, error) {
	roles, err := GetRolesForSubject(ctx, subject)
	if err != nil {
		return nil, err
	}

	roleCodes := make([]string, 0, len(roles))
	for _, role := range roles {
		roleCodes = append(roleCodes, roleCodeFromKey(role))
	}
	return roleCodes, nil
}

// HasRoleForUser 判断用户是否拥有指定角色。
func HasRoleForUser(ctx context.Context, userId int, roleCode string) (bool, error) {
	return HasRoleForSubject(ctx, userKey(userId), roleCode)
}

// HasRoleForSubject 判断主体是否拥有指定角色。
func HasRoleForSubject(ctx context.Context, subject, roleCode string) (bool, error) {
	if roleCode == "" {
		return false, nil
	}
	roles, err := GetRolesForSubject(ctx, subject)
	if err != nil {
		return false, err
	}
	return containsRole(roles, roleKey(roleCode)), nil
}

// HasAnyRoleForUser 判断用户是否拥有任意一个指定角色。
func HasAnyRoleForUser(ctx context.Context, userId int, roleCodes []string) (bool, error) {
	return HasAnyRoleForSubject(ctx, userKey(userId), roleCodes)
}

// HasAnyRoleForSubject 判断主体是否拥有任意一个指定角色。
func HasAnyRoleForSubject(ctx context.Context, subject string, roleCodes []string) (bool, error) {
	if len(roleCodes) == 0 {
		return false, nil
	}
	roles, err := GetRolesForSubject(ctx, subject)
	if err != nil {
		return false, err
	}
	roleSet := makeRoleSet(roles)
	for _, roleCode := range roleCodes {
		if roleCode == "" {
			continue
		}
		if _, ok := roleSet[roleKey(roleCode)]; ok {
			return true, nil
		}
	}
	return false, nil
}

// HasAllRolesForUser 判断用户是否拥有全部指定角色。
func HasAllRolesForUser(ctx context.Context, userId int, roleCodes []string) (bool, error) {
	return HasAllRolesForSubject(ctx, userKey(userId), roleCodes)
}

// HasAllRolesForSubject 判断主体是否拥有全部指定角色。
func HasAllRolesForSubject(ctx context.Context, subject string, roleCodes []string) (bool, error) {
	if len(roleCodes) == 0 {
		return true, nil
	}
	roles, err := GetRolesForSubject(ctx, subject)
	if err != nil {
		return false, err
	}
	roleSet := makeRoleSet(roles)
	for _, roleCode := range roleCodes {
		if roleCode == "" {
			continue
		}
		if _, ok := roleSet[roleKey(roleCode)]; !ok {
			return false, nil
		}
	}
	return true, nil
}

// BatchAddRolesForUser 批量为用户添加角色，会先清空旧角色。
func BatchAddRolesForUser(ctx context.Context, userId int, roleCodes []string) error {
	return BatchAddRolesForSubject(ctx, userKey(userId), roleCodes)
}

// BatchAddRolesForSubject 批量为主体添加角色，会先清空旧角色。
func BatchAddRolesForSubject(ctx context.Context, subject string, roleCodes []string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return BatchAddRolesForSubject(ctx, subject, roleCodes) })
	}
	if err := DeleteRolesForSubject(ctx, subject); err != nil {
		return err
	}

	return AddRolesForSubject(ctx, subject, roleCodes)
}

// SetRolesForUser 设置用户角色，会先清空旧角色。
func SetRolesForUser(ctx context.Context, userId int, roleCodes []string) error {
	return BatchAddRolesForUser(ctx, userId, roleCodes)
}

// SetRolesForSubject 设置主体角色，会先清空旧角色。
func SetRolesForSubject(ctx context.Context, subject string, roleCodes []string) error {
	return BatchAddRolesForSubject(ctx, subject, roleCodes)
}

// AddPermissionForRole 为角色添加权限码。
func AddPermissionForRole(ctx context.Context, roleCode, permission string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return AddPermissionForRole(ctx, roleCode, permission) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}
	if permission == "" {
		return nil
	}

	if _, err = enforcer.AddPolicy(roleKey(roleCode), permission, "*"); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// DeletePermissionForRole 删除角色的指定权限码。
func DeletePermissionForRole(ctx context.Context, roleCode, permission string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeletePermissionForRole(ctx, roleCode, permission) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}

	if _, err = enforcer.RemoveFilteredPolicy(0, roleKey(roleCode), permission); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// DeletePermissionsForRole 删除角色的所有权限码。
func DeletePermissionsForRole(ctx context.Context, roleCode string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeletePermissionsForRole(ctx, roleCode) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}

	if _, err = enforcer.RemoveFilteredPolicy(0, roleKey(roleCode)); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// BatchAddPermissionsForRole 批量更新角色权限码，会先清空旧权限。
func BatchAddPermissionsForRole(ctx context.Context, roleCode string, permissions []string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
			return BatchAddPermissionsForRole(ctx, roleCode, permissions)
		})
	}
	if err := DeletePermissionsForRole(ctx, roleCode); err != nil {
		return err
	}

	if containsPermission(permissions, "*") {
		return AddPermissionForRole(ctx, roleCode, "*")
	}

	seen := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		if permission == "" {
			continue
		}
		if _, ok := seen[permission]; ok {
			continue
		}
		seen[permission] = struct{}{}

		if err := AddPermissionForRole(ctx, roleCode, permission); err != nil {
			return err
		}
	}

	return nil
}

// GetPermissionsForRole 获取角色的所有权限码。
func GetPermissionsForRole(ctx context.Context, roleCode string) ([]string, error) {
	if err := ensureFreshPolicy(ctx); err != nil {
		return nil, err
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return nil, err
	}

	policies, err := enforcer.GetFilteredPolicy(0, roleKey(roleCode))
	if err != nil {
		return nil, err
	}
	permissions := make([]string, 0, len(policies))
	seen := make(map[string]struct{}, len(policies))
	for _, policy := range policies {
		if len(policy) < 2 {
			continue
		}
		permission := policy[1]
		if _, ok := seen[permission]; ok {
			continue
		}
		seen[permission] = struct{}{}
		permissions = append(permissions, permission)
	}

	if containsPermission(permissions, "*") {
		return []string{"*"}, nil
	}

	return permissions, nil
}

// GetPermissionsForUser 获取用户的所有权限码，包括其角色继承的权限。
func GetPermissionsForUser(ctx context.Context, userId int) ([]string, error) {
	return GetPermissionsForSubject(ctx, userKey(userId))
}

// GetPermissionsForSubject 获取主体的所有权限码，包括其角色继承的权限。
func GetPermissionsForSubject(ctx context.Context, subject string) ([]string, error) {
	if err := ensureFreshPolicy(ctx); err != nil {
		return nil, err
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return nil, err
	}
	return permissionsForSubject(enforcer, subject)
}

func permissionsForSubject(enforcer *casbin.SyncedEnforcer, subject string) ([]string, error) {
	subject = normalizeSubject(subject)
	if subject == "" {
		return []string{}, nil
	}

	permissions := make([]string, 0)
	seen := make(map[string]struct{})

	rolePermissions, err := enforcer.GetImplicitPermissionsForUser(subject)
	if err != nil {
		return nil, err
	}
	for _, policy := range rolePermissions {
		if len(policy) < 2 {
			continue
		}
		permission := policy[1]
		if _, ok := seen[permission]; ok {
			continue
		}
		seen[permission] = struct{}{}
		permissions = append(permissions, permission)
	}

	if containsPermission(permissions, "*") {
		return []string{"*"}, nil
	}

	return permissions, nil
}

// EnforcePermission 检查用户是否拥有指定权限码。
func EnforcePermission(ctx context.Context, userId int, permission string) (bool, error) {
	return EnforcePermissionForSubject(ctx, userKey(userId), permission)
}

// EnforcePermissionForSubject 检查主体是否拥有指定权限码。
func EnforcePermissionForSubject(ctx context.Context, subject, permission string) (bool, error) {
	if err := ensureFreshPolicy(ctx); err != nil {
		return false, err
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return false, err
	}
	subject = normalizeSubject(subject)
	if subject == "" || permission == "" {
		return false, nil
	}

	return enforcer.Enforce(subject, permission)
}

// DeleteUser 删除用户的所有 Casbin 角色和直接权限。
func DeleteUser(ctx context.Context, userId int) error {
	return DeleteSubject(ctx, userKey(userId))
}

// DeleteRole 删除角色及其所有关联。
func DeleteRole(ctx context.Context, roleCode string) error {
	if ctx.Value(policyTransactionKey{}) == nil {
		return Transaction(ctx, func(ctx context.Context, _ gdb.TX) error { return DeleteRole(ctx, roleCode) })
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return err
	}

	key := roleKey(roleCode)
	if _, err = enforcer.RemoveFilteredPolicy(0, key); err != nil {
		return err
	}

	if _, err = enforcer.RemoveFilteredGroupingPolicy(1, key); err != nil {
		return err
	}
	return ReloadPolicy(ctx)
}

// GetUsersForRole 获取拥有某个角色的所有用户。
func GetUsersForRole(ctx context.Context, roleCode string) ([]string, error) {
	if err := ensureFreshPolicy(ctx); err != nil {
		return nil, err
	}
	enforcer, err := GetEnforcer(ctx)
	if err != nil {
		return nil, err
	}

	return enforcer.GetUsersForRole(roleKey(roleCode))
}

func containsRole(roles []string, role string) bool {
	for _, item := range roles {
		if item == role {
			return true
		}
	}
	return false
}

func makeRoleSet(roles []string) map[string]struct{} {
	roleSet := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		roleSet[role] = struct{}{}
	}
	return roleSet
}

func containsPermission(permissions []string, permission string) bool {
	for _, item := range permissions {
		if item == permission {
			return true
		}
	}
	return false
}

func permissionMatch(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return false, nil
	}
	requestPermission, ok := args[0].(string)
	if !ok {
		return false, nil
	}
	policyPermission, ok := args[1].(string)
	if !ok {
		return false, nil
	}

	return permissionMatches(requestPermission, policyPermission), nil
}

func permissionMatches(requestPermission, policyPermission string) bool {
	if policyPermission == "*" || requestPermission == policyPermission {
		return true
	}
	if strings.HasSuffix(policyPermission, ":*") {
		prefix := strings.TrimSuffix(policyPermission, ":*")
		return requestPermission == prefix || strings.HasPrefix(requestPermission, prefix+":")
	}
	return false
}
