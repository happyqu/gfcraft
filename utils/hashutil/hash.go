package hashutil

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"io"
	"os"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"
)

const passwordDefaultCost = 12

// SHA256 returns the SHA-256 hex digest of data.
func SHA256(data string) string {
	return hex.EncodeToString(SHA256Bytes(data))
}

// SHA256Bytes returns the raw SHA-256 digest bytes of data.
func SHA256Bytes(data string) []byte {
	sum := sha256.Sum256([]byte(data))
	return sum[:]
}

// SHA256File returns the SHA-256 hex digest of filePath.
func SHA256File(filePath string) (string, error) {
	data, err := SHA256FileBytes(filePath)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(data), nil
}

// SHA256FileBytes returns the raw SHA-256 digest bytes of filePath.
func SHA256FileBytes(filePath string) ([]byte, error) {
	return hashFile(filePath, sha256.New())
}

// SHA512 returns the SHA-512 hex digest of data.
func SHA512(data string) string {
	return hex.EncodeToString(SHA512Bytes(data))
}

// SHA512Bytes returns the raw SHA-512 digest bytes of data.
func SHA512Bytes(data string) []byte {
	sum := sha512.Sum512([]byte(data))
	return sum[:]
}

// SHA512File returns the SHA-512 hex digest of filePath.
func SHA512File(filePath string) (string, error) {
	data, err := SHA512FileBytes(filePath)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(data), nil
}

// SHA512FileBytes returns the raw SHA-512 digest bytes of filePath.
func SHA512FileBytes(filePath string) ([]byte, error) {
	return hashFile(filePath, sha512.New())
}

// Password returns a Laravel-style bcrypt password hash with an embedded random salt.
func Password(ctx context.Context, plain string) (string, error) {
	cost := g.Cfg().MustGet(ctx, "app.password.cost", passwordDefaultCost).Int()
	hash, err := bcrypt.GenerateFromPassword(passwordValue(ctx, plain), cost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// VerifyPassword verifies a Laravel-style bcrypt password hash.
func VerifyPassword(ctx context.Context, plain, stored string) (bool, error) {
	if stored == "" {
		return false, nil
	}

	if err := bcrypt.CompareHashAndPassword([]byte(stored), passwordValue(ctx, plain)); err != nil {
		return false, nil
	}
	return true, nil
}

func hashFile(filePath string, h hash.Hash) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if _, err = io.Copy(h, file); err != nil {
		return nil, err
	}

	return h.Sum(nil), nil
}

func passwordValue(ctx context.Context, plain string) []byte {
	key := g.Cfg().MustGet(ctx, "app.password.key", "").Bytes()
	return passwordValueWithKey(plain, key)
}

func passwordValueWithKey(plain string, key []byte) []byte {
	if len(key) == 0 {
		return []byte(plain)
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(plain))
	return []byte(hex.EncodeToString(mac.Sum(nil)))
}

// MD5 返回 32 位 MD5 字符串，默认小写；upper 为 true 时返回大写。
func MD5(value string, upper ...bool) string {
	sum := md5.Sum([]byte(value))
	result := hex.EncodeToString(sum[:])
	if len(upper) > 0 && upper[0] {
		return strings.ToUpper(result)
	}

	return result
}
