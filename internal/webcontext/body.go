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
	return rawText(string(raw), limit)
}

func rawText(raw string, limit int) string {
	if len(raw) > limit || !utf8.ValidString(raw) || strings.IndexByte(raw, 0) >= 0 {
		return omitted
	}
	// 保持单行，避免请求中的控制字符干扰日志展示。
	return strings.Map(func(c rune) rune {
		if c < ' ' || c == 127 || c == '\u2028' || c == '\u2029' {
			return ' '
		}
		return c
	}, raw)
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
