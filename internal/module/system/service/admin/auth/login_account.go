package auth

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	adminOperationLog "github.com/happyqu/gfcraft/internal/module/system/service/admin/operationlog"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// LoginAccount 是从系统账号表读取的可用账号。密码哈希不对业务或 JSON 暴露。
type LoginAccount struct {
	user *entity.SysUser
}

func (a *LoginAccount) valid() bool {
	return a != nil && a.user != nil && a.user.Id > 0 && a.user.Status == 1
}

func (a *LoginAccount) ID() int {
	if !a.valid() {
		return 0
	}
	return a.user.Id
}

func (a *LoginAccount) Username() string {
	if !a.valid() {
		return ""
	}
	return a.user.Username
}

func (a *LoginAccount) Email() string {
	if !a.valid() {
		return ""
	}
	return a.user.Email
}

func (a *LoginAccount) Phone() string {
	if !a.valid() {
		return ""
	}
	return a.user.Phone
}

// PasswordVersion 可用于服务端多步认证挑战绑定；不应将其作为客户端凭据。
func (a *LoginAccount) PasswordVersion() string {
	if !a.valid() {
		return ""
	}
	return hashutil.SHA256(a.user.Password)
}

// VerifyPassword 使用框架现有密码规则验证账号的密码。
func (a *LoginAccount) VerifyPassword(ctx context.Context, password string) (bool, error) {
	if !a.valid() {
		return false, exception.Error("账号无效或不可用", 401)
	}
	return hashutil.VerifyPassword(ctx, password, a.user.Password)
}

// FindLoginAccount 按用户名查询启用的系统管理员账号，不代表已认证。
func FindLoginAccount(ctx context.Context, username string) (*LoginAccount, error) {
	return findLoginAccount(ctx, dao.SysUser.Columns().Username, username)
}

// FindLoginAccountByID 按服务端已确定的 ID 查询启用账号，不代表已认证。
func FindLoginAccountByID(ctx context.Context, userID int) (*LoginAccount, error) {
	if userID <= 0 {
		return nil, exception.Error("用户名或密码错误")
	}
	return findLoginAccount(ctx, dao.SysUser.Columns().Id, userID)
}

func findLoginAccount(ctx context.Context, field string, value any) (*LoginAccount, error) {
	var user *entity.SysUser
	err := dao.SysUser.Ctx(ctx).
		Where(field, value).
		Where(dao.SysUser.Columns().Status, 1).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Id <= 0 {
		return nil, exception.Error("用户名或密码错误")
	}
	if user.IsFrozen != 0 {
		return nil, exception.Error("账号已冻结，请找回密码或联系管理员重置密码")
	}
	return &LoginAccount{user: user}, nil
}

// CheckLoginRate 复用框架 Redis 登录频率限制，包含 IP 与账号维度。
func CheckLoginRate(request *ghttp.Request, username string) error {
	return checkLoginRate(request.Context(), username, config.ClientIP(request))
}

// CheckLoginIP 复用系统登录 IP 白名单与黑名单。
func CheckLoginIP(request *ghttp.Request) error {
	ip := config.ClientIP(request)
	if ip == "" {
		return exception.Error("无法识别登录IP", 403)
	}
	if err := checkLoginIP(request.Context(), ip); err != nil {
		return exception.Error(err.Error(), 403)
	}
	return nil
}

// RecordLoginAttempt 记录一次最终登录结果。err 不应包含密码、验证码等敏感信息。
// 日志故障仅记服务端错误，保持默认登录行为。
func RecordLoginAttempt(request *ghttp.Request, username string, account *LoginAccount, startedAt time.Time, err error) {
	ctx := request.Context()
	input := &adminOperationLog.CreateInput{
		Username:     username,
		Module:       "auth",
		Action:       "login",
		ResourceType: "auth",
		Description:  "login auth",
		RequestData:  loginRequestData(username),
		IpAddress:    config.ClientIP(request),
		UserAgent:    request.UserAgent(),
		Duration:     int(time.Since(startedAt).Milliseconds()),
	}
	if account.valid() {
		input.UserId = account.ID()
		input.Username = account.Username()
		input.ResourceId = gconvString(account.ID())
	}
	if err != nil {
		input.Status = 0
		input.ErrorMsg = err.Error()
	} else {
		input.Status = 1
	}
	if logErr := adminOperationLog.Create(ctx, input); logErr != nil {
		g.Log().Error(ctx, logErr)
	}
}
