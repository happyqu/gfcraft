package password

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/utils/exception"
)

type changePolicy struct {
	Enabled    bool `json:"enabled"`
	FirstLogin bool `json:"firstLogin"`
	MaxAgeDays int  `json:"maxAgeDays"`
}

func (p changePolicy) required(user *entity.SysUser, now time.Time) bool {
	if !p.Enabled {
		return false
	}
	since := user.PasswordChangedAt
	if since == nil {
		if p.FirstLogin {
			return true
		}
		since = user.CreatedAt
	}
	if p.MaxAgeDays == 0 {
		return false
	}
	return since == nil || !now.Before(since.Time.AddDate(0, 0, p.MaxAgeDays))
}

// ChangeRequired 在登录签发会话前及已有会话鉴权时执行同一策略。
func ChangeRequired(ctx context.Context, user *entity.SysUser) (bool, error) {
	v, err := g.Cfg().Get(ctx, "adminx.login.passwordChange")
	if err != nil {
		return false, exception.Error("读取强制改密配置失败")
	}
	if v == nil || v.IsNil() {
		return false, nil
	}
	policy := changePolicy{FirstLogin: true, MaxAgeDays: 90}
	data, err := v.MarshalJSON()
	if err != nil || json.Unmarshal(data, &policy) != nil || policy.MaxAgeDays < 0 {
		return false, exception.Error("adminx.login.passwordChange 配置无效")
	}
	return policy.required(user, time.Now()), nil
}
