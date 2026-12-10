package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/happyqu/gfcraft/api/admin/system/v1"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/model/entity"
	adminOperationLog "github.com/happyqu/gfcraft/internal/module/system/service/admin/operationlog"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/storage"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

// Login 管理员登录。
func Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	res = &v1.LoginRes{}
	startedAt := time.Now()
	request := g.RequestFromCtx(ctx)
	if err = checkLoginRate(ctx, req.Username, request.GetClientIp()); err != nil {
		return nil, err
	}
	logInput := &adminOperationLog.CreateInput{
		Username:     req.Username,
		Module:       "auth",
		Action:       "login",
		ResourceType: "auth",
		Description:  "login auth",
		RequestData:  loginRequestData(req.Username),
		IpAddress:    request.GetClientIp(),
		UserAgent:    request.UserAgent(),
	}
	defer func() {
		logInput.Duration = int(time.Since(startedAt).Milliseconds())
		if err != nil {
			logInput.Status = 0
			logInput.ErrorMsg = err.Error()
		} else {
			logInput.Status = 1
		}
		if logErr := adminOperationLog.Create(ctx, logInput); logErr != nil {
			g.Log().Error(ctx, logErr)
		}
	}()

	if err = checkLoginIP(ctx, logInput.IpAddress); err != nil {
		return nil, exception.Error(err.Error(), 403)
	}

	var user *entity.SysUser
	err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Username, req.Username).
		Where(dao.SysUser.Columns().Status, 1).
		Scan(&user)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, exception.Error("用户名或密码错误")
	}
	logInput.UserId = user.Id
	logInput.Username = user.Username
	logInput.ResourceId = gconvString(user.Id)

	passwordOK, err := hashutil.VerifyPassword(ctx, req.Password, user.Password)
	if err != nil {
		return nil, err
	}

	if !passwordOK {
		return nil, exception.Error("用户名或密码错误")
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

	avatar, err := storage.ResolveURL(ctx, user.Avatar)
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

	var tokenBytes [16]byte
	if _, err = rand.Read(tokenBytes[:]); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes[:])

	session := g.RequestFromCtx(ctx).Session
	session.Set("token", token)
	session.Set("userId", user.Id)
	// 密码变更后旧会话立即失效，不在 Session 中保存密码哈希本身。
	session.Set("passwordVersion", hashutil.SHA256(user.Password))
	session.Set("username", user.Username)
	session.Set("nickname", user.Nickname)
	session.Set("session_ttl", time.Now().Add(time.Hour*24))

	res.Token = token
	res.UserInfo = userInfo
	return res, nil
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
		IpAddress:    request.GetClientIp(),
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
