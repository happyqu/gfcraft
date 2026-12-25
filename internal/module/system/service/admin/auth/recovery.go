package auth

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/cache"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// ForgotPasswordEnabled 仅在省略配置时默认开启，显式空值或类型错误时关闭。
func ForgotPasswordEnabled(ctx context.Context) bool {
	// 从父节点读取，区分缺失的键与显式 null。
	login, err := g.Cfg().Get(ctx, "adminx.login")
	if err != nil {
		return false
	}
	if login == nil {
		return true
	}
	settings, ok := login.Val().(map[string]any)
	if !ok {
		return false
	}
	raw, exists := settings["forgotPassword"]
	if !exists {
		return true
	}
	recovery, ok := raw.(map[string]any)
	if !ok {
		return false
	}
	enabled, exists := recovery["enabled"]
	if !exists {
		return true
	}
	return enabled == true
}

func frozenError(ctx context.Context) error {
	if ForgotPasswordEnabled(ctx) {
		return exception.Error("账号已冻结，请尝试找回密码或联系管理员重置密码")
	}
	return exception.Error("账号已冻结，请联系管理员重置密码")
}

// 同一账号的失败计数串行更新，密码已重置时忽略旧请求。
func recordPasswordFailure(ctx context.Context, a *LoginAccount, limit int, window time.Duration) error {
	frozen := false
	err := dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		c := dao.SysUser.Columns()
		var current *entity.SysUser
		if err := dao.SysUser.Ctx(ctx).Where(c.Id, a.ID()).Where(c.Status, 1).LockUpdate().Scan(&current); err != nil {
			return err
		}
		if current == nil || current.Password != a.user.Password {
			return nil
		}
		if current.IsFrozen != 0 {
			frozen = true
			return nil
		}
		// 首次错误开启固定窗口。登录成功或重置密码后数据库计数为零，
		// 下一次错误覆盖旧窗口；窗口自然过期后也从 1 重新计数。
		key := "admin:login:failure-window:" + strconv.Itoa(current.Id)
		failures := 1
		var err error
		if current.LoginFailures == 0 {
			err = cache.Put(ctx, key, 1, window)
		} else {
			var started bool
			started, err = cache.Add(ctx, key, 1, window)
			if !started {
				failures = current.LoginFailures + 1
			}
		}
		if err != nil {
			return exception.Error("登录服务暂不可用，请稍后重试", 503)
		}
		fields := g.Map{c.LoginFailures: failures}
		if failures >= limit {
			fields[c.IsFrozen] = 1
			frozen = true
		}
		_, err = dao.SysUser.Ctx(ctx).Where(c.Id, a.ID()).Data(fields).Update()
		return err
	})
	if err != nil {
		return err
	}
	if frozen {
		return frozenError(ctx)
	}
	return nil
}

func RecoverPassword(ctx context.Context, req *v1.RecoverPasswordReq) (*v1.RecoverPasswordRes, error) {
	if !ForgotPasswordEnabled(ctx) {
		return nil, exception.Error("未开启自助找回密码，请联系管理员", 403)
	}
	r := g.RequestFromCtx(ctx)
	if err := CheckLoginRate(r, "recover:"+req.Username); err != nil {
		return nil, err
	}
	if err := CheckLoginIP(r); err != nil {
		return nil, err
	}
	smtp, err := mailSettings(ctx)
	if err != nil {
		return nil, err
	}
	if smtp.Validate() != nil {
		return nil, exception.Error("未配置找回密码邮箱，请联系管理员")
	}
	sending := req.EmailCode == "" && req.NewPassword == ""
	if sending {
		username, email := req.Username, req.Email
		return requestRecoveryCode(ctx, username, email, func() { go sendRecoveryCode(username, email, smtp) })
	}
	if len(req.EmailCode) != 6 || req.NewPassword == "" {
		return nil, exception.Error("请输入六位验证码和新密码")
	}
	if err := password.Validate(ctx, req.NewPassword); err != nil {
		return nil, err
	}
	a, err := recoveryAccount(ctx, req.Username, req.Email)
	if err != nil {
		return nil, err
	}
	if a == nil || recoveryCode.verify(ctx, a, req.EmailCode) != nil {
		return nil, exception.Error("邮箱验证码错误或已过期")
	}
	if err := resetRecoveredPassword(ctx, a, req.NewPassword); err != nil {
		return nil, err
	}
	return &v1.RecoverPasswordRes{Reset: true}, nil
}

// 找回密码允许冻结账号，但不允许已停用、已删除的账号。
func recoveryAccount(ctx context.Context, username, email string) (*LoginAccount, error) {
	var user *entity.SysUser
	c := dao.SysUser.Columns()
	if err := dao.SysUser.Ctx(ctx).Where(c.Username, username).Where(c.Status, 1).Scan(&user); err != nil {
		return nil, err
	}
	if user == nil || !strings.EqualFold(strings.TrimSpace(user.Email), strings.TrimSpace(email)) {
		return nil, nil
	}
	return &LoginAccount{user: user}, nil
}

// 发码请求统一受理，账号匹配、每账号冷却和 SMTP 结果均不进入公开响应。
func requestRecoveryCode(ctx context.Context, username, email string, dispatch func()) (*v1.RecoverPasswordRes, error) {
	key := "admin:recover:request:" + hashutil.SHA256(strings.ToLower(strings.TrimSpace(username))+"\x00"+strings.ToLower(strings.TrimSpace(email)))
	allowed, err := cache.Add(ctx, key, 1, time.Minute)
	if err != nil {
		return nil, exception.Error("验证码服务暂不可用", 503)
	}
	if allowed {
		dispatch()
	}
	return &v1.RecoverPasswordRes{}, nil
}

func sendRecoveryCode(username, email string, smtp emailConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	a, err := recoveryAccount(ctx, username, email)
	if err != nil {
		g.Log().Error(ctx, "找回密码账号查询失败")
		return
	}
	if a == nil {
		return
	}
	if err := recoveryCode.send(ctx, a, smtp); err != nil {
		g.Log().Warningf(ctx, "找回密码邮件未发送: %v", err)
	}
}

func resetRecoveredPassword(ctx context.Context, a *LoginAccount, plain string) error {
	same, err := a.VerifyPassword(ctx, plain)
	if err != nil {
		return err
	}
	if same {
		return exception.Error("新密码不能与原密码相同")
	}
	hash, err := password.Hash(ctx, plain)
	if err != nil {
		return err
	}
	return applyPasswordChange(ctx, a, hash, true)
}

// 仅邮箱找回允许解冻。登录改密不能覆盖并发冻结或其他密码重置。
func applyPasswordChange(ctx context.Context, a *LoginAccount, hash string, recovering bool) error {
	c := dao.SysUser.Columns()
	model := dao.SysUser.Ctx(ctx).Where(c.Id, a.ID()).Where(c.Status, 1).Where(c.Password, a.user.Password)
	if a.Email() == "" {
		model = model.Where("(email IS NULL OR email = '')")
	} else {
		model = model.Where(c.Email, a.Email())
	}
	if !recovering {
		model = model.Where(c.IsFrozen, 0)
	}
	result, err := model.Data(password.ChangeFields(hash)).Update()
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return exception.Error("账号已变化，请重新验证")
	}
	return nil
}
