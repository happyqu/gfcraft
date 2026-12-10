package auth

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/happyqu/gfcraft/internal/model/entity"
	"github.com/happyqu/gfcraft/utils/hashutil"
)

func TestLoginAccountDoesNotExposePasswordHash(t *testing.T) {
	account := &LoginAccount{user: &entity.SysUser{
		Id: 7, Username: "alice", Email: "alice@example.com", Phone: "123",
		Password: "stored-hash", Status: 1,
	}}
	if account.ID() != 7 || account.Username() != "alice" || account.Email() != "alice@example.com" || account.Phone() != "123" {
		t.Fatal("account identity is incorrect")
	}
	if got := account.PasswordVersion(); got != hashutil.SHA256("stored-hash") {
		t.Fatalf("unexpected password version: %q", got)
	}
	data, err := json.Marshal(account)
	if err != nil || strings.Contains(string(data), "stored-hash") {
		t.Fatalf("password hash exposed by JSON: %s, %v", data, err)
	}
	account.user.Password = "changed-hash"
	if account.PasswordVersion() == hashutil.SHA256("stored-hash") {
		t.Fatal("password change did not change version")
	}
}

func TestCompleteLoginRejectsInvalidAccountBeforeSessionAccess(t *testing.T) {
	for _, account := range []*LoginAccount{
		nil,
		{},
		{user: &entity.SysUser{Id: 0, Status: 1}},
		{user: &entity.SysUser{Id: 7, Status: 0}},
	} {
		if _, err := CompleteLogin(nil, account); err == nil {
			t.Fatal("invalid account accepted")
		}
		if ok, err := account.VerifyPassword(context.Background(), "anything"); ok || err == nil {
			t.Fatalf("invalid account password verified: %v, %v", ok, err)
		}
	}
}
