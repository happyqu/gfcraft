package credential

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTokenKeyAndInvalidCredentials(t *testing.T) {
	token := strings.Repeat("ab", tokenBytes)
	key, err := tokenKey(token)
	if err != nil || key == token || len(key) != 64 {
		t.Fatalf("unexpected token key, err=%v", err)
	}
	other, err := tokenKey(strings.Repeat("cd", tokenBytes))
	if err != nil || other == key {
		t.Fatal("distinct tokens must have distinct lookup keys")
	}
	for _, invalid := range []string{"", "old-session-token", strings.Repeat("z", 64), token+"a"} {
		if _, err := Lookup(context.Background(), invalid); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid token accepted: %v", err)
		}
		if id, err := Revoke(context.Background(), invalid); err != nil || id.UserID != 0 {
			t.Fatalf("invalid logout = %v, %v", id, err)
		}
	}
}

func TestRequestIdentityDoesNotLeak(t *testing.T) {
	ctx := context.Background()
	want := Identity{UserID: 17, Username: "admin", PasswordVersion: "version"}
	if got := FromContext(WithIdentity(ctx, want)); got != want {
		t.Fatalf("authenticated identity = %v", got)
	}
	if got := FromContext(ctx); got.UserID != 0 {
		t.Fatal("authentication leaked to another request")
	}
}
