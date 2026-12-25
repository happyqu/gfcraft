package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/handler"
	"github.com/happyqu/gfcraft/internal/dao"
	adminOperationLog "github.com/happyqu/gfcraft/internal/module/system/service/admin/operationlog"
	"github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/storage"
	"github.com/happyqu/gfcraft/utils/exception"
)

// LoginFunc 一次完整的登录处理。直接接收原始请求，业务端可自由读取任意字段、
// 自行决定如何写响应，无需定义请求结构体。
type LoginFunc func(r *ghttp.Request)

// LoginHandler 登录总入口。业务端可整体替换以完全接管登录流程，
// 包括自定义请求体、登录因子、账号来源、凭据校验与会话签发。
//
//	adminAuth.LoginHandler = func(r *ghttp.Request) {
//		email := r.Get("email").String()
//		code := r.Get("code").String()
//		// ... 自行校验 ...
//		handler.Success("OK", g.Map{"token": token}, r)
//	}
var LoginHandler LoginFunc = Login

// Login 默认管理员登录：用户名 + 密码。
func Login(r *ghttp.Request) {
	var req *v1.LoginReq
	if err := r.Parse(&req); err != nil {
		handler.WriteError(r, err)
		return
	}

	res, err := login(r.Context(), req)
	if err != nil {
		handler.WriteError(r, err)
		return
	}
	handler.Success("OK", res, r)
}

// login 默认登录流程，使用与自定义登录相同的公共能力。
func login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	request := g.RequestFromCtx(ctx)
	startedAt := time.Now()
	if err = CheckLoginRate(request, req.Username); err != nil {
		return nil, err
	}

	var account *LoginAccount
	defer func() {
		if res != nil && (res.MFARequired || res.PasswordChangeRequired) {
			return
		}
		RecordLoginAttempt(request, req.Username, account, startedAt, err)
	}()

	if err = CheckLoginIP(request); err != nil {
		return nil, err
	}
	account, err = FindLoginAccount(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	settings, err := loginSettings(ctx)
	if err != nil {
		return nil, err
	}
	passwordOK, err := account.VerifyPassword(ctx, req.Password)
	if err != nil {
		return nil, err
	}
	if !passwordOK {
		if err := recordPasswordFailure(ctx, account, settings.Lockout.MaxAttempts, settings.resetInterval); err != nil {
			return nil, err
		}
		return nil, exception.Error("用户名或密码错误")
	}

	changeRequired, err := password.ChangeRequired(ctx, account.user)
	if err != nil {
		return nil, err
	}
	if changeRequired && req.NewPassword != "" {
		if req.NewPassword == req.Password {
			return nil, exception.Error("新密码不能与原密码相同")
		}
		if err := password.Validate(ctx, req.NewPassword); err != nil {
			return nil, err
		}
	}
	if settings.EmailMFA.Enabled {
		if req.EmailCode == "" {
			smtp, err := mailSettings(ctx)
			if err != nil {
				return nil, err
			}
			if err := loginCode.send(ctx, account, smtp); err != nil {
				return nil, err
			}
			return &v1.LoginRes{MFARequired: true, MaskedEmail: maskEmail(account.Email()), PasswordChangeRequired: changeRequired}, nil
		}
		if changeRequired && req.NewPassword == "" {
			return &v1.LoginRes{MFARequired: true, PasswordChangeRequired: true}, nil
		}
		if err := loginCode.verify(ctx, account, req.EmailCode); err != nil {
			return nil, err
		}
	}
	if changeRequired {
		if req.NewPassword == "" {
			return &v1.LoginRes{PasswordChangeRequired: true}, nil
		}
		hash, err := password.Hash(ctx, req.NewPassword)
		if err != nil {
			return nil, err
		}
		if err := applyPasswordChange(ctx, account, hash, false); err != nil {
			return nil, err
		}
		account.user.Password = hash
	}
	return CompleteLogin(request, account)
}

// CompleteLogin 仅在业务已完成所有凭据及安全策略验证后签发后台会话。
// 它不代替密码、验证码、限流或 IP 检查；业务自行决定认证流程。
func CompleteLogin(request *ghttp.Request, account *LoginAccount) (*v1.LoginRes, error) {
	if !account.valid() {
		return nil, exception.Error("账号无效或不可用", 401)
	}
	if request == nil || request.Session == nil {
		return nil, exception.Error("登录会话不可用")
	}
	ctx := request.Context()
	// 自定义认证可能经历多步，签发前重新检查账号状态和密码版本。
	current, err := FindLoginAccountByID(ctx, account.ID())
	if err != nil {
		return nil, err
	}
	if current.Email() != account.Email() || current.PasswordVersion() != account.PasswordVersion() {
		return nil, exception.Error("账号状态或密码已变化，请重新登录", 401)
	}
	user := current.user
	required, err := password.ChangeRequired(ctx, user)
	if err != nil {
		return nil, err
	}
	if required {
		return &v1.LoginRes{PasswordChangeRequired: true}, nil
	}

	roleData, err := dao.SysUserRole.Ctx(ctx).
		LeftJoin(dao.SysRole.Table(), dao.SysRole.Columns().Id, dao.SysUserRole.Columns().RoleId).
		Where(dao.SysUserRole.Columns().UserId, user.Id).
		Fields(dao.SysRole.Columns().Name, dao.SysRole.Columns().Code).
		All()
	if err != nil {
		return nil, err
	}

	var roleNames []string
	var roleCodes []string
	for _, role := range roleData {
		roleNames = append(roleNames, role["name"].String())
		roleCodes = append(roleCodes, role["code"].String())
	}

	permissions, err := coreCasbin.PermissionsFor(ctx, coreCasbin.AdminSubject(user.Id))
	if err != nil {
		return nil, err
	}

	avatarCtx := storage.WithDisk(ctx, storage.UploadDiskName(ctx))
	avatar, err := storage.ResolveURL(avatarCtx, user.Avatar)
	if err != nil {
		return nil, err
	}
	userInfo := g.Map{
		"id":          user.Id,
		"username":    user.Username,
		"nickname":    user.Nickname,
		"avatar":      avatar,
		"email":       user.Email,
		"phone":       user.Phone,
		"roles":       roleNames,
		"roleCodes":   roleCodes,
		"permissions": permissions,
	}

	if _, err = dao.SysUser.Ctx(ctx).Where("id", user.Id).Where("password", user.Password).Where("is_frozen", 0).WhereGT("login_failures", 0).Data("login_failures", 0).Update(); err != nil {
		return nil, err
	}
	var tokenBytes [16]byte
	if _, err = rand.Read(tokenBytes[:]); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes[:])

	// 保持现有会话字段及有效期行为，不在 Session 中保存密码哈希本身。
	if err := config.PersistSession(request, g.Map{
		"token":           token,
		"userId":          user.Id,
		"passwordVersion": current.PasswordVersion(),
		"username":        user.Username,
		"nickname":        user.Nickname,
		"session_ttl":     time.Now().Add(time.Hour * 24),
	}); err != nil {
		return nil, exception.Error("登录会话不可用，请稍后重试", 503)
	}
	return &v1.LoginRes{Token: token, UserInfo: userInfo}, nil
}

// Logout 管理员登出。
func Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	res = &v1.LogoutRes{}
	startedAt := time.Now()
	request := g.RequestFromCtx(ctx)

	session := request.Session
	userId := session.MustGet("userId").Int()
	username := session.MustGet("username").String()
	session.Remove("token")
	session.Remove("userId")
	session.Remove("username")
	session.Remove("nickname")

	logInput := &adminOperationLog.CreateInput{
		UserId:       userId,
		Username:     username,
		Module:       "auth",
		Action:       "logout",
		ResourceType: "auth",
		ResourceId:   gconvString(userId),
		Description:  "logout auth",
		IpAddress:    config.ClientIP(request),
		UserAgent:    request.UserAgent(),
		Status:       1,
		Duration:     int(time.Since(startedAt).Milliseconds()),
	}
	if logErr := adminOperationLog.Create(ctx, logInput); logErr != nil {
		g.Log().Error(ctx, logErr)
	}

	return res, nil
}

func loginRequestData(username string) string {
	data, err := json.Marshal(g.Map{"username": username})
	if err != nil {
		return ""
	}
	return string(data)
}

func gconvString(value any) string {
	return g.NewVar(value).String()
}
