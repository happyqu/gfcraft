package user

import (
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/do"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/access"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// List 获取用户列表。
func List(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	res = &v1.UserListRes{}
	admin := coreCasbin.AdminScope()

	model := dao.SysUser.Ctx(ctx)

	if req.Username != "" {
		model = model.WhereLike(dao.SysUser.Columns().Username, "%"+req.Username+"%")
	}
	if req.Status != nil {
		model = model.Where(dao.SysUser.Columns().Status, *req.Status)
	}

	res.Total, err = model.Count()
	if err != nil {
		return nil, err
	}

	var users []*entity.SysUser
	err = model.FieldsEx(dao.SysUser.Columns().Password).Page(req.Page, req.PageSize).
		Order(dao.SysUser.Columns().Id + " DESC").
		Scan(&users)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int, 0, len(users))
	for _, user := range users {
		userIDs = append(userIDs, user.Id)
	}
	roleIDsByUser, err := listRoleIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	var userList []g.Map
	for _, user := range users {
		roleCodes, err := coreCasbin.Roles(ctx, admin.Subject(user.Id))
		if err != nil {
			return nil, err
		}

		userList = append(userList, g.Map{
			"user":      user,
			"roleCodes": roleCodes,
			"roleIds":   roleIDsByUser[user.Id],
		})
	}

	res.List = userList
	return res, nil
}

// listRoleIDs 批量读取当前页的角色关联，保留未绑定用户的空值。
func listRoleIDs(ctx context.Context, userIDs []int) (map[int][]int, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	cols := dao.SysUserRole.Columns()
	records, err := dao.SysUserRole.Ctx(ctx).Fields(cols.UserId, cols.RoleId).
		WhereIn(cols.UserId, userIDs).OrderAsc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	roles := make(map[int][]int, len(userIDs))
	for _, record := range records {
		userID := record[cols.UserId].Int()
		roles[userID] = append(roles[userID], record[cols.RoleId].Int())
	}
	return roles, nil
}

// Create 创建用户。
func Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.UserCreateRes, error) { return Create(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:user:create"); err != nil {
		return nil, err
	}
	res = &v1.UserCreateRes{}
	admin := coreCasbin.AdminScope()
	roleIds := uniqueRoleIds(req.RoleIds)
	if len(roleIds) != len(req.RoleIds) {
		return nil, exception.Error("存在无效或重复角色")
	}
	if err = access.CheckRoles(ctx, roleIds); err != nil {
		return nil, err
	}

	count, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Username, req.Username).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.Error("用户名已存在")
	}

	hashedPassword, err := password.Hash(ctx, req.Password)
	if err != nil {
		return nil, err
	}

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := dao.SysUser.Ctx(ctx).Data(do.SysUser{
			Username: req.Username,
			Password: hashedPassword,
			Nickname: req.Nickname,
			Avatar:   req.Avatar,
			Email:    req.Email,
			Phone:    req.Phone,
			Status:   req.Status,
		}).Insert()
		if err != nil {
			return err
		}

		userId, err := result.LastInsertId()
		if err != nil {
			return err
		}
		res.Id = int(userId)

		if len(roleIds) > 0 {
			var roles []*entity.SysRole
			err = dao.SysRole.Ctx(ctx).
				WhereIn(dao.SysRole.Columns().Id, roleIds).
				Scan(&roles)
			if err != nil {
				return err
			}

			var roleCodes []string
			for _, role := range roles {
				roleCodes = append(roleCodes, role.Code)
			}
			if err = admin.SetRoles(ctx, admin.Subject(res.Id), roleCodes...); err != nil {
				return err
			}
		}

		if len(roleIds) > 0 {
			for _, roleId := range roleIds {
				_, err = dao.SysUserRole.Ctx(ctx).Data(do.SysUserRole{
					UserId: res.Id,
					RoleId: roleId,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return res, err
}

// Update 更新用户。
func Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.UserUpdateRes, error) { return Update(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:user:update"); err != nil {
		return nil, err
	}
	res = &v1.UserUpdateRes{}
	admin := coreCasbin.AdminScope()
	roleIds := uniqueRoleIds(req.RoleIds)
	if len(roleIds) != len(req.RoleIds) {
		return nil, exception.Error("存在无效或重复角色")
	}
	if err = access.CheckRoles(ctx, roleIds, req.Id); err != nil {
		return nil, err
	}
	if err = access.CheckUser(ctx, req.Id); err != nil {
		return nil, err
	}
	actorID, err := access.CurrentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if actorID == req.Id && req.Status != 1 {
		return nil, exception.Error("不能注销当前登录账号")
	}
	c := dao.SysUser.Columns()
	fields := g.Map{
		c.Nickname: req.Nickname,
		c.Avatar:   req.Avatar,
		c.Email:    req.Email,
		c.Phone:    req.Phone,
		c.Status:   req.Status,
	}
	if req.PasswordChangedAt != nil {
		fields[c.PasswordChangedAt] = nil
		if raw := *req.PasswordChangedAt; raw != "" {
			changed, err := time.ParseInLocation(time.DateTime, raw, time.Local)
			if err != nil || changed.Year() < 1000 {
				return nil, exception.Error("密码修改时间格式无效")
			}
			if changed.After(time.Now()) {
				return nil, exception.Error("密码修改时间不能晚于当前时间")
			}
			fields[c.PasswordChangedAt] = raw
		}
	}
	if req.IsFrozen != nil {
		if *req.IsFrozen != 0 && *req.IsFrozen != 1 {
			return nil, exception.Error("登录冻结状态无效")
		}
		if actorID == req.Id && *req.IsFrozen == 1 {
			return nil, exception.Error("不能冻结当前登录账号")
		}
		if *req.IsFrozen == 1 {
			fields[c.IsFrozen] = 1
		}
	}

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if req.IsFrozen != nil && *req.IsFrozen == 0 {
			// 仅在实际解冻时清零，普通资料编辑保留登录失败次数。
			if _, err := dao.SysUser.Ctx(ctx).Where("id", req.Id).Where("is_frozen", 1).
				Data(do.SysUser{IsFrozen: 0, LoginFailures: 0}).Update(); err != nil {
				return err
			}
		}
		_, err := dao.SysUser.Ctx(ctx).
			Where(dao.SysUser.Columns().Id, req.Id).
			Data(fields).Update()
		if err != nil {
			return err
		}

		if len(roleIds) > 0 {
			var roles []*entity.SysRole
			err = dao.SysRole.Ctx(ctx).
				WhereIn(dao.SysRole.Columns().Id, roleIds).
				Scan(&roles)
			if err != nil {
				return err
			}

			var roleCodes []string
			for _, role := range roles {
				roleCodes = append(roleCodes, role.Code)
			}

			err = admin.SetRoles(ctx, admin.Subject(req.Id), roleCodes...)
			if err != nil {
				return err
			}
		} else {
			err = coreCasbin.ClearRoles(ctx, admin.Subject(req.Id))
			if err != nil {
				return err
			}
		}

		_, err = dao.SysUserRole.Ctx(ctx).Unscoped().
			Where(dao.SysUserRole.Columns().UserId, req.Id).
			Delete()
		if err != nil {
			return err
		}

		if len(roleIds) > 0 {
			for _, roleId := range roleIds {
				_, err = dao.SysUserRole.Ctx(ctx).Data(do.SysUserRole{
					UserId: req.Id,
					RoleId: roleId,
				}).Insert()
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return res, err
}

// Delete 删除用户。
func Delete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.UserDeleteRes, error) { return Delete(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:user:delete"); err != nil {
		return nil, err
	}
	res = &v1.UserDeleteRes{}
	if err = access.CheckUser(ctx, req.Id); err != nil {
		return nil, err
	}
	actorID, err := access.CurrentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if actorID == req.Id {
		return nil, exception.Error("不能删除当前登录账号")
	}

	err = coreCasbin.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysUser.Ctx(ctx).
			Where(dao.SysUser.Columns().Id, req.Id).
			Delete()
		if err != nil {
			return err
		}

		err = coreCasbin.DeleteSubject(ctx, coreCasbin.AdminScope().Subject(req.Id))
		if err != nil {
			return err
		}

		_, err = dao.SysUserRole.Ctx(ctx).
			Where(dao.SysUserRole.Columns().UserId, req.Id).
			Delete()
		if err != nil {
			return err
		}

		return nil
	})

	return res, err
}

// Detail 获取用户详情。
func Detail(ctx context.Context, req *v1.UserDetailReq) (res *v1.UserDetailRes, err error) {
	res = &v1.UserDetailRes{}
	admin := coreCasbin.AdminScope()

	var user *entity.SysUser
	err = dao.SysUser.Ctx(ctx).FieldsEx(dao.SysUser.Columns().Password).
		Where(dao.SysUser.Columns().Id, req.Id).
		Scan(&user)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, exception.Error("用户不存在")
	}

	roleCodes, err := coreCasbin.Roles(ctx, admin.Subject(req.Id))
	if err != nil {
		return nil, err
	}

	var roleIds []int
	roleArray, err := dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().UserId, req.Id).
		Array(dao.SysUserRole.Columns().RoleId)
	if err != nil {
		return nil, err
	}
	for _, v := range roleArray {
		roleIds = append(roleIds, v.Int())
	}

	res.User = g.Map{
		"user":      user,
		"roleCodes": roleCodes,
		"roleIds":   roleIds,
	}

	return res, nil
}

// Permissions 获取用户权限。
func Permissions(ctx context.Context, req *v1.UserPermissionsReq) (res *v1.UserPermissionsRes, err error) {
	res = &v1.UserPermissionsRes{}

	permissions, err := coreCasbin.PermissionsFor(ctx, coreCasbin.AdminSubject(req.Id))
	if err != nil {
		return nil, err
	}

	res.Permissions = permissions
	return res, nil
}

// CurrentPermissions 获取当前登录用户权限。
func CurrentPermissions(ctx context.Context, req *v1.UserCurrentPermissionsReq) (res *v1.UserCurrentPermissionsRes, err error) {
	res = &v1.UserCurrentPermissionsRes{}

	userIdStr := g.RequestFromCtx(ctx).Session.MustGet("userId").String()
	if userIdStr == "" {
		return nil, exception.Error("用户未登录", 401)
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		return nil, exception.Error("用户ID无效", 401)
	}

	permissions, err := coreCasbin.PermissionsFor(ctx, coreCasbin.AdminSubject(userId))
	if err != nil {
		return nil, err
	}

	res.Permissions = permissions
	return res, nil
}

// ChangePassword 修改用户密码。
func ChangePassword(ctx context.Context, req *v1.UserChangePasswordReq) (res *v1.UserChangePasswordRes, err error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.UserChangePasswordRes, error) { return ChangePassword(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:user:update"); err != nil {
		return nil, err
	}
	res = &v1.UserChangePasswordRes{}
	if err = access.CheckUser(ctx, req.Id); err != nil {
		return nil, err
	}

	count, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, req.Id).Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, exception.Error("用户不存在")
	}

	hashedPassword, err := password.Hash(ctx, req.NewPassword)
	if err != nil {
		return nil, err
	}

	_, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, req.Id).
		Data(password.ResetFields(hashedPassword)).
		Update()
	if err != nil {
		return nil, err
	}

	return res, nil
}

// CurrentChangePassword 修改当前用户密码。
func CurrentChangePassword(ctx context.Context, req *v1.UserCurrentChangePasswordReq) (res *v1.UserCurrentChangePasswordRes, err error) {
	res = &v1.UserCurrentChangePasswordRes{}

	userIdStr := g.RequestFromCtx(ctx).Session.MustGet("userId").String()
	if userIdStr == "" {
		return nil, exception.Error("用户未登录", 401)
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		return nil, exception.Error("用户ID无效", 401)
	}

	var user *entity.SysUser
	err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, userId).
		Scan(&user)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, exception.Error("用户不存在")
	}

	if same, err := hashutil.VerifyPassword(ctx, req.NewPassword, user.Password); err != nil {
		return nil, err
	} else if same {
		return nil, exception.Error("新密码不能与原密码相同")
	}
	newHashedPassword, err := password.Hash(ctx, req.NewPassword)
	if err != nil {
		return nil, err
	}

	result, err := dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, userId).
		Where("password", user.Password).Where("is_frozen", 0).Data(password.ChangeFields(newHashedPassword)).
		Update()
	if err != nil {
		return nil, err
	}
	if n, err := result.RowsAffected(); err != nil {
		return nil, err
	} else if n != 1 {
		return nil, exception.Error("账号状态已变化，请重新登录", 401)
	}

	return res, nil
}

func uniqueRoleIds(roleIds []int) []int {
	if len(roleIds) == 0 {
		return nil
	}

	seen := make(map[int]struct{}, len(roleIds))
	unique := make([]int, 0, len(roleIds))
	for _, roleId := range roleIds {
		if roleId <= 0 {
			continue
		}
		if _, ok := seen[roleId]; ok {
			continue
		}
		seen[roleId] = struct{}{}
		unique = append(unique, roleId)
	}
	return unique
}

// ChangeStatus 仅修改用户状态，保留资料和全部授权。
func ChangeStatus(ctx context.Context, req *v1.UserChangeStatusReq) (*v1.UserChangeStatusRes, error) {
	if !coreCasbin.InTransaction(ctx) {
		return coreCasbin.TransactionResult(ctx, func(ctx context.Context) (*v1.UserChangeStatusRes, error) { return ChangeStatus(ctx, req) })
	}

	if err := access.CheckOperation(ctx, "admin:sys:user:update"); err != nil {
		return nil, err
	}
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		return nil, exception.Error("status 必须为 0 或 1")
	}
	if err := access.CheckUser(ctx, req.Id); err != nil {
		return nil, err
	}
	actorID, err := access.CurrentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if actorID == req.Id && *req.Status == 0 {
		return nil, exception.Error("不能注销当前登录账号")
	}
	if _, err := dao.SysUser.Ctx(ctx).Where("id", req.Id).Data("status", *req.Status).Update(); err != nil {
		return nil, err
	}
	return &v1.UserChangeStatusRes{}, nil
}
