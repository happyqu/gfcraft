package password

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/happyqu/gfcraft/internal/model/entity"
)

func TestPasswordChangePolicy(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	user := &entity.SysUser{CreatedAt: gtime.New(now)}
	p := changePolicy{FirstLogin: true, MaxAgeDays: 90}
	if p.required(user, now) {
		t.Fatal("disabled policy")
	}
	p.Enabled = true
	if !p.required(user, now) {
		t.Fatal("first login")
	}
	p.FirstLogin = false
	expiry := now.AddDate(0, 0, 90)
	if p.required(user, expiry.Add(-time.Second)) || !p.required(user, expiry) {
		t.Fatal("expiry boundary")
	}
	user.PasswordChangedAt = gtime.New(expiry)
	if p.required(user, expiry) || !p.required(user, expiry.AddDate(0, 0, 90)) {
		t.Fatal("changed password expiry")
	}
	p.MaxAgeDays = 0
	p.FirstLogin = true
	if p.required(user, expiry) {
		t.Fatal("first login only")
	}
}
