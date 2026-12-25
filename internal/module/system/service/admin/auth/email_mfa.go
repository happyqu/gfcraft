package auth

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"mime"
	"net"

	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/happyqu/gfcraft/cache"
	"github.com/happyqu/gfcraft/utils/exception"
	"github.com/happyqu/gfcraft/utils/hashutil"
	"github.com/happyqu/gfcraft/utils/validate"
)

type loginConfig struct {
	Lockout struct {
		MaxAttempts int    `json:"maxAttempts"`
		ResetAfter  string `json:"resetAfter"`
	} `json:"lockout"`
	resetInterval time.Duration
	IPWhitelist   *bool       `json:"ipWhitelist"`
	EmailMFA      emailConfig `json:"emailMFA"`
}

type emailTemplate struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type emailConfig struct {
	Templates struct {
		Login         emailTemplate `json:"login"`
		ResetPassword emailTemplate `json:"resetPassword"`
	} `json:"templates"`
	Enabled  bool
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func loginSettings(ctx context.Context) (loginConfig, error) {
	var cfg loginConfig
	cfg.Lockout.MaxAttempts = 5
	cfg.Lockout.ResetAfter = "15m"
	cfg.EmailMFA.Port = 465
	v, err := g.Cfg().Get(ctx, "adminx.login")
	if err != nil {
		return cfg, exception.Error("登录配置读取失败")
	}
	if v != nil {
		data, err := v.MarshalJSON()
		if err != nil || json.Unmarshal(data, &cfg) != nil {
			return cfg, exception.Error("登录配置无效")
		}
	}
	cfg.resetInterval, err = time.ParseDuration(cfg.Lockout.ResetAfter)
	if err != nil || cfg.resetInterval < time.Millisecond {
		return cfg, exception.Error("adminx.login.lockout.resetAfter 必须是至少 1ms 的有效时长，例如 15m")
	}
	if cfg.Lockout.MaxAttempts < 1 {
		return cfg, exception.Error("adminx.login.lockout.maxAttempts 必须大于零")
	}
	return cfg, nil
}

type codePurpose string

const (
	codeTTL                  = 5 * time.Minute
	loginCode    codePurpose = "mfa"
	recoveryCode codePurpose = "reset"
)

func (purpose codePurpose) codeDigest(a *LoginAccount, code string) string {
	return hashutil.SHA256(fmt.Sprintf("%s:%d:%s:%s:%s", purpose, a.ID(), a.PasswordVersion(), a.Email(), code))
}

func (purpose codePurpose) send(ctx context.Context, a *LoginAccount, c emailConfig) error {
	to := strings.TrimSpace(a.Email())
	if !validate.Mailbox(to) {
		return exception.Error("账号未绑定有效邮箱，请联系管理员")
	}
	unavailable := exception.Error("验证码发送失败，请稍后重试", 503)
	key := "admin:login:" + string(purpose) + ":" + strconv.Itoa(a.ID())
	ok, err := cache.Add(ctx, key+":send", 1, time.Minute)
	if err != nil {
		return unavailable
	}
	if !ok {
		return exception.Error("请在上次发送一分钟后重试", 429)
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return unavailable
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if err := purpose.deliverCode(ctx, c, to, code); err != nil {
		return unavailable
	}
	if err := cache.Put(ctx, key, purpose.codeDigest(a, code), codeTTL); err != nil {
		return unavailable
	}
	return nil
}

func (purpose codePurpose) verify(ctx context.Context, a *LoginAccount, code string) error {
	key := "admin:login:" + string(purpose) + ":" + strconv.Itoa(a.ID())
	invalid := exception.Error("邮箱验证码错误或已过期")
	unavailable := exception.Error("验证码服务暂不可用", 503)
	digest, err := cache.Get[string](ctx, key)
	if errors.Is(err, cache.ErrMiss) {
		return invalid
	}
	if err != nil {
		return unavailable
	}
	attempts, err := cache.IncrementWithTTL(ctx, key+":tries:"+digest, 1, codeTTL)
	if err != nil {
		return unavailable
	}
	if attempts > 5 {
		return exception.Error("验证码尝试次数过多，请重新发送", 429)
	}
	if digest != purpose.codeDigest(a, code) {
		return invalid
	}
	// 并发提交时只有一个请求可以取走验证码。
	deleted, err := cache.DeleteIfEqual(ctx, key, digest)
	if err != nil {
		return unavailable
	}
	if !deleted {
		return invalid
	}
	return nil
}

func (purpose codePurpose) renderEmail(c emailConfig, code string) (string, string, error) {
	t := c.Templates.Login
	subject, label := "AdminX login code", "后台登录"
	if purpose == recoveryCode {
		t = c.Templates.ResetPassword
		subject, label = "AdminX password reset code", "后台密码重置"
	}
	if strings.TrimSpace(t.Subject) != "" {
		subject = t.Subject
	}
	if strings.ContainsAny(subject, "\r\n") {
		return "", "", errors.New("邮件标题不能包含换行符")
	}
	body := t.Body
	if strings.TrimSpace(body) == "" {
		body = label + "验证码为 {{.Code}}，{{.Minutes}} 分钟内有效，请勿泄露。"
	}
	if !strings.Contains(body, "{{.Code}}") {
		return "", "", errors.New("邮件正文缺少 {{.Code}}")
	}
	vars := strings.NewReplacer("{{.Code}}", code, "{{.Minutes}}", strconv.Itoa(int(codeTTL/time.Minute)))
	return vars.Replace(subject), vars.Replace(body), nil
}

func (purpose codePurpose) deliverCode(ctx context.Context, c emailConfig, to, code string) error {
	if !validate.Mailbox(c.From) || c.Host == "" || c.Username == "" || c.Password == "" {
		return errors.New("SMTP 配置不完整")
	}
	subject, body, err := purpose.renderEmail(c, code)
	if err != nil {
		return err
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

func maskEmail(address string) string {
	local, domain, ok := strings.Cut(strings.TrimSpace(address), "@")
	if !ok || local == "" || domain == "" || strings.Contains(domain, "@") {
		return ""
	}
	chars := []rune(local)
	prefix := ""
	if len(chars) > 1 {
		prefix = string(chars[0])
	}
	return prefix + "***@" + domain
}
