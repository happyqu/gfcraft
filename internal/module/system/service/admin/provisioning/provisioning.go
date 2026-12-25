package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	appconfig "github.com/happyqu/gfcraft/config"
	"github.com/happyqu/gfcraft/internal/dao"
	"github.com/happyqu/gfcraft/internal/database/deploylock"
	"github.com/happyqu/gfcraft/internal/database/migration"
	adminPassword "github.com/happyqu/gfcraft/internal/module/system/service/admin/password"
	coreCasbin "github.com/happyqu/gfcraft/internal/service/casbin"
	"github.com/happyqu/gfcraft/utils/validate"
)

const superRole = "admin:administrator"

func SeedSystem(ctx context.Context, db *sql.DB) error {
	err := deploylock.WithLock(ctx, db, func(conn *sql.Conn) error {
		if err := migration.RequireReady(ctx, conn); err != nil {
			return err
		}
		now, err := appconfig.DatabaseTime(ctx)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, role := range []struct{ code, name string }{{superRole, "超级管理员"}, {"admin:admin", "管理员"}, {"admin:user", "普通用户"}} {
			var id int
			var deleted sql.NullString
			err = tx.QueryRowContext(ctx, "SELECT id,deleted_at FROM sys_role WHERE code=?", role.code).Scan(&id, &deleted)
			if errors.Is(err, sql.ErrNoRows) {
				_, err = tx.ExecContext(ctx, "INSERT INTO sys_role(name,code,status,created_at,updated_at) VALUES(?,?,1,?,?)", role.name, role.code, now, now)
			} else if err == nil && deleted.Valid {
				return fmt.Errorf("built-in role %s is soft-deleted; restore it explicitly", role.code)
			}
			if err != nil {
				return err
			}
		}
		// 仅补充超级管理员基础权限，不给普通角色或已有用户追加授权。
		if err = ensureRule(ctx, tx, "p", "role:"+superRole, "admin:*", "*"); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err == nil {
		coreCasbin.PublishPolicyVersion(ctx)
	}
	return err
}

func ensureRule(ctx context.Context, tx *sql.Tx, ptype, v0, v1, v2 string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO casbin_rule(ptype,v0,v1,v2,v3,v4,v5)
 SELECT ?,?,?,?,'','','' WHERE NOT EXISTS (
 SELECT 1 FROM casbin_rule WHERE ptype=? AND v0=? AND v1=? AND v2=? AND v3='' AND v4='' AND v5='')`, ptype, v0, v1, v2, ptype, v0, v1, v2)
	return err
}

func ValidateAdmin(username, password string) error {
	if strings.TrimSpace(username) != username || utf8.RuneCountInString(username) < 3 || utf8.RuneCountInString(username) > 50 {
		return fmt.Errorf("用户名需为 3–50 个字符，不能有首尾空白")
	}
	for _, r := range username {
		if r < ' ' || r == 127 {
			return fmt.Errorf("username contains a control character")
		}
	}
	if utf8.RuneCountInString(password) < 8 || utf8.RuneCountInString(password) > 100 || strings.TrimSpace(password) == "" {
		return fmt.Errorf("密码需为 8–100 个字符")
	}
	return nil
}

func CreateAdmin(ctx context.Context, db *sql.DB, username, password, email string) (int64, error) {
	if err := ValidateAdmin(username, password); err != nil {
		return 0, err
	}
	email = strings.TrimSpace(email)
	enabled, err := g.Cfg().Get(ctx, "adminx.login.emailMFA.enabled", false)
	if err != nil {
		return 0, err
	}
	if enabled.Bool() && email == "" {
		return 0, errors.New("已开启邮箱 MFA，必须指定 --email")
	}
	if email != "" && (!validate.Mailbox(email) || utf8.RuneCountInString(email) > 100) {
		return 0, errors.New("--email 必须为有效邮箱地址且不超过 100 个字符")
	}
	hash, err := adminPassword.Hash(ctx, password)
	if err != nil {
		return 0, err
	}
	var id int64
	err = deploylock.WithLock(ctx, db, func(conn *sql.Conn) error {
		if err := migration.RequireReady(ctx, conn); err != nil {
			return err
		}
		now, err := appconfig.DatabaseTime(ctx)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM sys_user WHERE username=?", username).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("username already exists (including soft-deleted accounts); password was not changed")
		}
		var roleID int
		if err = tx.QueryRowContext(ctx, "SELECT id FROM sys_role WHERE code=? AND status=1 AND deleted_at IS NULL", superRole).Scan(&roleID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("enabled super administrator role missing; run seed:system first")
			}
			return err
		}
		result, err := tx.ExecContext(ctx, "INSERT INTO sys_user(username,password,nickname,email,status,created_at,updated_at) VALUES(?,?,?,NULLIF(?,''),1,?,?)", username, hash, username, email, now, now)
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO sys_user_role(user_id,role_id,created_at,updated_at) VALUES(?,?,?,?)", id, roleID, now, now); err != nil {
			return err
		}
		if err = ensureRule(ctx, tx, "g", fmt.Sprintf("admin:user:%d", id), "role:"+superRole, ""); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		return 0, err
	}
	coreCasbin.PublishPolicyVersion(ctx)
	return id, nil
}

// ResetAdminPassword 供部署人员重置现有后台账号的密码，沿用 DAO 的软删除过滤。
func ResetAdminPassword(ctx context.Context, username, password string) error {
	if username == "" {
		return errors.New("用户名不能为空")
	}
	hashedPassword, err := adminPassword.Hash(ctx, password)
	if err != nil {
		return err
	}
	cols := dao.SysUser.Columns()
	result, err := dao.SysUser.Ctx(ctx).
		Where(cols.Username, username).
		Data(adminPassword.ResetFields(hashedPassword)).
		Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("后台用户 %q 不存在或已删除", username)
	}
	return nil
}
