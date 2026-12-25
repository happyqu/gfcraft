// Package mail 使用隐式 TLS 发送纯文本邮件。
package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/happyqu/gfcraft/utils/validate"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func (c Config) Validate() error {
	if !validate.Mailbox(c.From) || c.Host == "" || c.Username == "" || c.Password == "" || c.Port < 1 || c.Port > 65535 {
		return errors.New("SMTP 配置不完整或无效")
	}
	return nil
}

// SendText 发送一封 UTF-8 纯文本邮件。
func (c Config) SendText(ctx context.Context, to, subject, body string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if !validate.Mailbox(to) || strings.ContainsAny(subject, "\r\n") {
		return errors.New("收件人或邮件标题无效")
	}
	deadline := time.Now().Add(12 * time.Second)
	dialer := tls.Dialer{NetDialer: &net.Dialer{Deadline: deadline}, Config: &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Auth(smtp.PlainAuth("", c.Username, c.Password, c.Host)); err != nil {
		return err
	}
	if err := client.Mail(c.From); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n", c.From, to, mime.BEncoding.Encode("UTF-8", subject), body)
	if err != nil {
		return err
	}
	return w.Close()
}
