package validate

import (
	"net/mail"
	"strings"
)

// Mailbox 校验用于 SMTP 信封和邮件头的单个纯邮箱地址。
func Mailbox(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && !strings.ContainsAny(s, "\r\n")
}
