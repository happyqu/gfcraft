package page

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/happyqu/gfcraft/adminx"
	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	adminUser "github.com/happyqu/gfcraft/internal/module/system/service/admin/user"
	"github.com/happyqu/gfcraft/utils/exception"
)

type UserPage struct{ adminx.BasePage }

func NewUserPage() *UserPage {
	return &UserPage{
		BasePage: adminx.NewBasePage("sys:user").
			WithTitle("用户管理").
			WithDao(dao.SysUser),
	}
}

func (p *UserPage) Grid() *adminx.Grid {
	cols := dao.SysUser.Columns()
	grid := adminx.NewGrid()
	grid.Column(cols.Id, "ID").Sortable().Width(80)
	grid.Column(cols.Username, "用户名").MinWidth(120)
	grid.Column(cols.Nickname, "昵称").MinWidth(120)
	grid.Column(cols.Email, "邮箱").MinWidth(180)
	grid.Column(cols.Phone, "电话").Width(130)
	grid.Column("role_names", "角色").MinWidth(180)
	// 标签显示中文，编辑开关仍从原始字段读取 0/1。
	grid.Column("frozen_label", "登录冻结").
		DisplayValue(func(_ any, row adminx.Row) any {
			return map[string]string{"0": "正常", "1": "已冻结"}[gconv.String(row["isFrozen"])]
		}).
		Label(map[string]string{"正常": adminx.TagType.Primary, "已冻结": adminx.TagType.Danger}).Width(100)
	grid.Column("status_label", "状态").
		DisplayValue(func(_ any, row adminx.Row) any {
			return map[string]string{"1": "启用", "0": "已注销"}[gconv.String(row["status"])]
		}).
		Label(map[string]string{"启用": adminx.TagType.Primary, "已注销": adminx.TagType.Danger}).Width(90)
	grid.Column(cols.CreatedAt, "创建时间").Width(180).Sortable()
	grid.Column(cols.UpdatedAt, "最后修改时间").Width(180).Sortable()
	grid.Column(cols.Avatar, "头像").Hide()
	grid.Column(cols.IsFrozen, "登录冻结").Hide().ExportableColumn(false)
	grid.Column(cols.Status, "状态").Hide().ExportableColumn(false)
	grid.Column(cols.PasswordChangedAt, "密码修改时间").Hide().ExportableColumn(false)
	grid.Column("role_ids", "角色ID").Hide().ExportableColumn(false)
	grid.DefaultSort(cols.Id, "desc")
	return grid
}

func (p *UserPage) Filter() *adminx.Filter {
	cols := dao.SysUser.Columns()
	filter := adminx.NewFilter()
	filter.Text(cols.Username, "用户名").Like()
	filter.Select(cols.Status, "状态").Options(adminx.OptionItems(1, "启用", 0, "已注销"))
	filter.DateRange(cols.CreatedAt, "创建时间")
	return filter
}

func (p *UserPage) Form() *adminx.Form {
	roleCols := dao.SysRole.Columns()
	form := adminx.NewForm()
	form.Select("role_ids", "角色").
		From(dao.SysRole.Table(), roleCols.Id, roleCols.Name).
		Multiple()
	return form
}

func (p *UserPage) Query() *adminx.Query {
	cols := dao.SysUser.Columns()
	return adminx.NewQuery(dao.SysUser).
		Select(
			"sys_user.id",
			"sys_user.username",
			"sys_user.nickname",
			"sys_user.avatar",
			"sys_user.email",
			"sys_user.phone",
			"sys_user.status",
			"sys_user.is_frozen",
			"sys_user.login_failures",
			"sys_user.created_at",
			"sys_user.updated_at",
			"sys_user.password_changed_at",
			"(SELECT GROUP_CONCAT(ur.role_id ORDER BY ur.role_id) FROM sys_user_role ur WHERE ur.user_id = sys_user.id AND ur.deleted_at IS NULL) AS role_ids",
			"(SELECT GROUP_CONCAT(r.name ORDER BY ur.role_id SEPARATOR ', ') FROM sys_user_role ur INNER JOIN sys_role r ON r.id = ur.role_id WHERE ur.user_id = sys_user.id AND ur.deleted_at IS NULL AND r.deleted_at IS NULL) AS role_names",
		).
		DefaultSort(cols.Id, "desc")
}

func (p *UserPage) Detail() *adminx.Detail {
	cols := dao.SysUser.Columns()
	detail := adminx.NewDetail()
	detail.Field(cols.Id, "ID")
	detail.Field(cols.Username, "用户名")
	detail.Field(cols.Nickname, "昵称")
	detail.Field(cols.Avatar, "头像").Image()
	detail.Field(cols.Email, "邮箱")
	detail.Field(cols.Phone, "电话")
	detail.Field("role_names", "角色")
	detail.Field(cols.Status, "状态").Using(adminx.OptionItems(1, "启用", 0, "已注销"))
	detail.Field(cols.IsFrozen, "登录冻结").Using(adminx.OptionItems(0, "正常", 1, "已冻结"))
	detail.Field(cols.LoginFailures, "连续登录失败次数")
	detail.Field(cols.CreatedAt, "创建时间")
	detail.Field(cols.UpdatedAt, "最后修改时间")
	detail.Field(cols.PasswordChangedAt, "密码修改时间")
	return detail
}

func (p *UserPage) Actions() *adminx.Actions {
	actions := adminx.NewActions().Create(false).Edit(false).Delete(false).BatchDelete(false)
	passwordPolicy, _ := password.CurrentPolicy(context.Background())

	actions.Page("create", "添加用户").
		Pinned().
		Type(adminx.ActionType.Primary).
		Access(adminx.Permission("sys:user:create")).
		Form(userCreateForm(passwordPolicy)).
		Handler(userCreateAction)

	actions.Row("edit", "编辑").
		Access(adminx.Permission("sys:user:update")).
		Form(userEditForm()).
		Handler(userEditAction)

	actions.Row("changePassword", "修改密码").
		Type(adminx.ActionType.Warning).
		Access(adminx.Permission("sys:user:update")).
		Form(userPasswordForm(passwordPolicy)).
		Handler(userChangePasswordAction)

	actions.Row("delete", "删除").
		Type(adminx.ActionType.Danger).
		Access(adminx.Permission("sys:user:delete")).
		Confirm("确认删除该用户？删除后该账号将无法继续登录。").
		Handler(userDeleteAction)

	actions.Batch("batchDelete", "批量删除").
		Type(adminx.ActionType.Danger).
		Access(adminx.Permission("sys:user:delete")).
		Confirm("确认删除选中的用户？").
		Handler(userBatchDeleteAction)

	actions.Batch("batchDisable", "批量注销").
		Type(adminx.ActionType.Warning).
		Access(adminx.Permission("sys:user:update")).
		Confirm("确认注销选中的用户？注销后将无法登录。").
		Handler(userBatchDisableAction)

	return actions
}

func userCreateForm(passwordPolicy password.Policy) *adminx.Form {
	cols := dao.SysUser.Columns()
	roleCols := dao.SysRole.Columns()
	form := adminx.NewForm()
	form.Text(cols.Username, "用户名").
		Required().
		Regex(`^.{3,50}$`, "用户名长度必须为 3-50 位")
	addUserPasswordField(form, cols.Password, "密码", passwordPolicy)
	form.Text(cols.Nickname, "昵称")
	form.Image(cols.Avatar, "头像").Removable()
	form.Email(cols.Email, "邮箱").
		Regex(`^$|^[^@\s]+@[^@\s]+\.[^@\s]+$`, "邮箱格式不正确")
	form.Text(cols.Phone, "电话")
	form.Select("roleIds", "角色").
		From(dao.SysRole.Table(), roleCols.Id, roleCols.Name).
		Multiple()
	form.Switch(cols.Status, "注销").ActiveValue(0).InactiveValue(1).Default(1)
	return form
}

func userEditForm() *adminx.Form {
	cols := dao.SysUser.Columns()
	roleCols := dao.SysRole.Columns()
	form := adminx.NewForm()
	form.Text(cols.Username, "用户名").Disabled()
	form.Text(cols.Nickname, "昵称")
	form.Image(cols.Avatar, "头像").Removable()
	form.Email(cols.Email, "邮箱").
		Regex(`^$|^[^@\s]+@[^@\s]+\.[^@\s]+$`, "邮箱格式不正确")
	form.Text(cols.Phone, "电话")
	form.Select("roleIds", "角色").
		From(dao.SysRole.Table(), roleCols.Id, roleCols.Name).
		Multiple()
	form.Datetime(cols.PasswordChangedAt, "密码修改时间").
		SubmitOnChange().
		Help("此时间用于计算密码有效期。清空后按初始密码处理，密码本身不变。")
	form.Switch(cols.IsFrozen, "登录冻结").SubmitOnChange()
	form.Switch(cols.Status, "注销").ActiveValue(0).InactiveValue(1)
	return form
}

func userPasswordForm(passwordPolicy password.Policy) *adminx.Form {
	form := adminx.NewForm()
	addUserPasswordField(form, "newPassword", "新密码", passwordPolicy)
	form.Password("confirmPassword", "确认密码").Required()
	form.Validator(func(ctx context.Context, data adminx.FormData) error {
		if data.String("newPassword") != data.String("confirmPassword") {
			return exception.Error("两次输入的密码不一致")
		}
		return nil
	})
	return form
}

func addUserPasswordField(form *adminx.Form, name, label string, policy password.Policy) {
	form.Password(name, label).
		Required().
		Help(policy.Help()).
		Regex(fmt.Sprintf(`^.{%d,%d}$`, policy.MinLength, policy.MaxLength), policy.LengthMessage())
}

func userCreateAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	status := 1
	if _, ok := req.Payload["status"]; ok {
		status = gconv.Int(req.Payload["status"])
	}
	if _, err := adminUser.Create(ctx, &v1.UserCreateReq{
		Username: gconv.String(req.Payload["username"]),
		Password: gconv.String(req.Payload["password"]),
		Nickname: gconv.String(req.Payload["nickname"]),
		Avatar:   gconv.String(req.Payload["avatar"]),
		Email:    gconv.String(req.Payload["email"]),
		Phone:    gconv.String(req.Payload["phone"]),
		Status:   status,
		RoleIds:  parseIDList(req.Payload["roleIds"]),
	}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "用户创建成功", RefreshGrid: true, CloseModal: true}, nil
}

func userEditAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	var isFrozen *int
	if value, ok := req.Payload["isFrozen"]; ok {
		raw := gconv.String(value)
		if raw != "0" && raw != "1" {
			return nil, exception.Error("登录冻结状态无效")
		}
		frozen := gconv.Int(raw)
		isFrozen = &frozen
	}
	var passwordChangedAt *string
	if value, ok := req.Payload["passwordChangedAt"]; ok {
		raw := gconv.String(value)
		passwordChangedAt = &raw
	}
	if _, err := adminUser.Update(ctx, &v1.UserUpdateReq{
		PasswordChangedAt: passwordChangedAt,
		IsFrozen:          isFrozen,
		Id:                req.ID,
		Nickname:          gconv.String(req.Payload["nickname"]),
		Avatar:            gconv.String(req.Payload["avatar"]),
		Email:             gconv.String(req.Payload["email"]),
		Phone:             gconv.String(req.Payload["phone"]),
		Status:            gconv.Int(req.Payload["status"]),
		RoleIds:           parseIDList(req.Payload["roleIds"]),
	}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "用户保存成功", RefreshGrid: true, CloseModal: true}, nil
}

func userChangePasswordAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if _, err := adminUser.ChangePassword(ctx, &v1.UserChangePasswordReq{
		Id:          req.ID,
		NewPassword: gconv.String(req.Payload["newPassword"]),
	}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "密码修改成功", RefreshGrid: true, CloseModal: true}, nil
}

func userDeleteAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	if _, err := adminUser.Delete(ctx, &v1.UserDeleteReq{Id: req.ID}); err != nil {
		return nil, err
	}
	return &adminx.ActionResult{Message: "用户删除成功", RefreshGrid: true}, nil
}

func userBatchDeleteAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	succeeded, failures := 0, make([]string, 0)
	for _, id := range req.IDs {
		if _, err := adminUser.Delete(ctx, &v1.UserDeleteReq{Id: id}); err != nil {
			failures = append(failures, fmt.Sprintf("%d: %v", id, err))
			continue
		}
		succeeded++
	}
	return userBatchResult("删除", succeeded, failures), nil
}

func userBatchDisableAction(ctx context.Context, req *adminx.ActionRequest) (*adminx.ActionResult, error) {
	status := 0
	succeeded, failures := 0, make([]string, 0)
	for _, id := range req.IDs {
		if _, err := adminUser.ChangeStatus(ctx, &v1.UserChangeStatusReq{Id: id, Status: &status}); err != nil {
			failures = append(failures, fmt.Sprintf("%d: %v", id, err))
			continue
		}
		succeeded++
	}
	return userBatchResult("注销", succeeded, failures), nil
}

func userBatchResult(action string, succeeded int, failures []string) *adminx.ActionResult {
	message := fmt.Sprintf("已%s %d 个用户", action, succeeded)
	if len(failures) > 0 {
		message += fmt.Sprintf("，%d 个失败：%v", len(failures), failures)
	}
	return &adminx.ActionResult{Message: message, RefreshGrid: true, CloseModal: true}
}

func parseIDList(value any) []int {
	var values []string
	switch items := value.(type) {
	case []string:
		values = items
	case []any:
		for _, item := range items {
			values = append(values, gconv.String(item))
		}
	case string:
		values = strings.Split(items, ",")
	default:
		if value != nil {
			values = []string{gconv.String(value)}
		}
	}

	seen := make(map[int]bool, len(values))
	result := make([]int, 0, len(values))
	for _, item := range values {
		id := gconv.Int(strings.TrimSpace(item))
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}
