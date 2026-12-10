package hashutil

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestSHA256(t *testing.T) {
	want := "63fecf970f81aeaa825df9959ee59af5224132e5b6ad15abc1aa6ec0c0135d4d"
	if got := SHA256("mrdede.com"); got != want {
		t.Fatalf("SHA256() = %q, want %q", got, want)
	}
	if got := hex.EncodeToString(SHA256Bytes("mrdede.com")); got != want {
		t.Fatalf("SHA256Bytes() = %q, want %q", got, want)
	}
}

func TestSHA512(t *testing.T) {
	got := SHA512("mrdede.com")
	want := "6c989aaa97175c9a8ede242e03064842c792f15e3249e24f17b52651dd4cc514d2fc24c91a62b5c5646944a1fe92eb578b4339a977400513715233db5046bfef"
	if got != want {
		t.Fatalf("SHA512() = %q, want %q", got, want)
	}
}

func TestHashFile(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "hash.txt")
	if err := os.WriteFile(filePath, []byte("mrdede.com"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	sha256Value, err := SHA256File(filePath)
	if err != nil {
		t.Fatalf("SHA256File() error = %v", err)
	}
	if sha256Value != SHA256("mrdede.com") {
		t.Fatalf("SHA256File() = %q, want %q", sha256Value, SHA256("mrdede.com"))
	}

	sha512Value, err := SHA512File(filePath)
	if err != nil {
		t.Fatalf("SHA512File() error = %v", err)
	}
	if sha512Value != SHA512("mrdede.com") {
		t.Fatalf("SHA512File() = %q, want %q", sha512Value, SHA512("mrdede.com"))
	}
}

func TestHashFileMissing(t *testing.T) {
	if _, err := SHA256File(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("SHA256File() error = nil, want error")
	}
}

func TestPassword(t *testing.T) {
	previous := g.Cfg().GetAdapter()
	adapter, err := gcfg.NewAdapterContent(`{"app":{"password":{"key":"unit-test-password-key","cost":4}}}`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
	ctx := context.Background()

	first, err := Password(ctx, "123456")
	if err != nil {
		t.Fatalf("Password() error = %v", err)
	}

	second, err := Password(ctx, "123456")
	if err != nil {
		t.Fatalf("Password() error = %v", err)
	}

	if first == second {
		t.Fatal("Password() generated identical hashes, want random salt")
	}
	if !strings.HasPrefix(first, "$2") || !strings.HasPrefix(second, "$2") {
		t.Fatalf("Password() generated non-bcrypt hashes: %q, %q", first, second)
	}

	ok, err := VerifyPassword(ctx, "123456", first)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if !ok {
		t.Fatal("VerifyPassword() = false, want true")
	}

	ok, err = VerifyPassword(ctx, "wrong-password", first)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if ok {
		t.Fatal("VerifyPassword() = true, want false")
	}

	if string(passwordValueWithKey("123456", []byte("first-system"))) == string(passwordValueWithKey("123456", []byte("second-system"))) {
		t.Fatal("passwordValueWithKey() generated identical values for different keys")
	}
}
