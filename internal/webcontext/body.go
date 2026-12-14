package webcontext

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/net/ghttp"
)

const (
	maxInput = 1 << 20
	omitted  = "[omitted]"
)

type replayBody struct {
	io.Reader
	io.Closer
}

type readFailure struct{ err error }

func (f readFailure) Read([]byte) (int, error) { return 0, f.err }

// 已知大小时复用 GoFrame 的正文缓存，分块传输最多探测 limit+1 字节。
func bodyData(r *ghttp.Request, limit int) string {
	if r.Body == nil || r.ContentLength == 0 {
		return ""
	}
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || r.Header.Get("Content-Encoding") != "" {
		return omitted
	}
	if kind == "multipart/form-data" {
		if r.MultipartForm == nil {
			return "[multipart]"
		}
		return uploadData(r.MultipartForm, limit)
	}
	isJSON := kind == "application/json" || strings.HasSuffix(kind, "+json")
	if (!isJSON && kind != "application/x-www-form-urlencoded") || r.ContentLength > int64(limit) {
		return omitted
	}
	var raw []byte
	if r.ContentLength > 0 {
		raw = r.GetBody()
	} else {
		original := r.Body
		raw, err = io.ReadAll(io.LimitReader(original, int64(limit)+1))
		var tail io.Reader = original
		if err != nil {
			tail = readFailure{err}
		} else if len(raw) <= limit {
			tail = http.NoBody
		}
		r.Body = &replayBody{io.MultiReader(bytes.NewReader(raw), tail), original}
	}
	if err != nil || len(raw) > limit {
		return omitted
	}
	if !isJSON {
		return formData(string(raw), limit)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil || len(bytes.TrimSpace(raw[decoder.InputOffset():])) != 0 {
		return omitted
	}
	return encode(value, limit)
}

func formData(raw string, limit int) string {
	if len(raw) > limit {
		return omitted
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return omitted
	}
	return encode(formValues(values), limit)
}

func formValues(values url.Values) map[string]any {
	data := make(map[string]any, len(values))
	for key, items := range values {
		if len(items) == 1 {
			data[key] = items[0]
		} else {
			data[key] = items
		}
	}
	return data
}

func uploadData(form *multipart.Form, limit int) string {
	size := 0
	for key, items := range form.Value {
		for _, item := range items {
			size += len(key) + len(item)
			if size > limit {
				return omitted
			}
		}
	}
	files := make(map[string]any)
	for key, group := range form.File {
		var items []map[string]any
		for _, file := range group {
			size += len(key) + len(file.Filename)
			if size > limit {
				return omitted
			}
			items = append(items, map[string]any{"name": file.Filename, "size": file.Size})
		}
		files[key] = items
	}
	return encode(map[string]any{"fields": formValues(form.Value), "files": files}, limit)
}

func encode(value any, limit int) string {
	Redact(value)
	data, err := json.Marshal(value)
	if err != nil {
		return omitted
	}
	if len(data) <= limit {
		return string(data)
	}
	if limit < 3 {
		return strings.Repeat(".", limit)
	}
	end := limit - 3
	for end > 0 && !utf8.RuneStart(data[end]) {
		end--
	}
	return string(data[:end]) + "…"
}

var normalizeKey = strings.NewReplacer("_", "", "-", "", ".", "", " ", "", "[", "", "]", "")

// Redact 只处理日志副本，不修改业务请求中的字段。
func Redact(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			normalized := normalizeKey.Replace(strings.ToLower(key))
			for _, name := range []string{"password", "passwd", "pwd", "token", "secret", "apikey", "apiv2key", "apiv3key", "authorization", "privatekey", "credential", "sessionid", "accesskey", "signkey", "cookie", "passphrase", "verificationcode", "captcha", "otp"} {
				if strings.Contains(normalized, name) {
					v[key] = "[REDACTED]"
					break
				}
			}
			Redact(item)
		}
	case []any:
		for _, item := range v {
			Redact(item)
		}
	}
}
