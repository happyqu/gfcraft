package webcontext

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gogf/gf/v2/net/ghttp"
)

func TestRequestParameters(t *testing.T) {
	for _, tc := range []struct{ kind, body, want string }{
		{"application/json; charset=utf-8", `{"id":12345678901234567890,"items":[{"apiKey":"private","password":"private"}]}`, `"id":12345678901234567890`},
		{"application/merge-patch+json", `{"name":"张三","access_token":"private"}`, `"name":"张三"`},
		{"application/x-www-form-urlencoded", "name=alice&password=private&role=a&role=b", "role=a&role=b"},
		{"application/json", `{"token":"private"`, `{"token":"private"`},
		{"application/octet-stream", "private", omitted},
	} {
		r := &ghttp.Request{Request: httptest.NewRequest("PATCH", "/orders?page=2&token=private", strings.NewReader(tc.body))}
		r.Header.Set("Content-Type", tc.kind)
		data := &requestFields{request: r, limit: 16384}
		for range 2 {
			got := data.String()
			if !strings.Contains(got, tc.want) || !strings.Contains(got, "query=page=2&token=private") {
				t.Fatal(got)
			}
		}
		if got := string(r.GetBody()); got != tc.body {
			t.Fatalf("request body changed: %q", got)
		}
	}
}

func TestRawTextKeepsLogOnOneLine(t *testing.T) {
	for _, separator := range []string{"\r", "\n", "\u2028", "\u2029"} {
		raw := "正文" + separator + "2026-12-14 11:00:00 [ERROR] text"
		if got := rawText(raw, 16384); got != "正文 2026-12-14 11:00:00 [ERROR] text" {
			t.Errorf("separator %q: got %q", separator, got)
		}
	}
}

func TestBodyLimit(t *testing.T) {
	raw := `{"password":"private","text":"` + strings.Repeat("中", 10000) + `"}`
	r := &ghttp.Request{Request: httptest.NewRequest("POST", "/?page=2", strings.NewReader(raw))}
	r.Header.Set("Content-Type", "application/json")
	if got := snapshot(r, 0); strings.Contains(got, "query=") || strings.Contains(got, "body=") {
		t.Fatal(got)
	}
	original := r.Body
	if got := bodyData(r, 16384); got != omitted || original != r.Body {
		t.Fatal("oversized request read")
	}
	r.ContentLength = -1
	if got := bodyData(r, 16384); got != omitted {
		t.Fatal("oversized chunked request logged")
	}
	if got := encode(map[string]any{"text": raw}, 16384); len(got) > 16384 || !strings.HasSuffix(got, "…") || !utf8.ValidString(got) {
		t.Fatal("invalid UTF-8 truncation")
	}
	if string(r.GetBody()) != raw {
		t.Fatal("truncated original request")
	}
}

func TestMultipart(t *testing.T) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("label", "sample"); err != nil {
		t.Fatal(err)
	}
	file, err := writer.CreateFormFile("upload", "test.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write([]byte("private")); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{16384, 128} {
		r := &ghttp.Request{Request: httptest.NewRequest("POST", "/upload", bytes.NewReader(buf.Bytes()))}
		r.Header.Set("Content-Type", writer.FormDataContentType())
		if got := bodyData(r, limit); got != "[multipart]" || r.MultipartForm != nil {
			t.Fatal("upload parsed by logging")
		}
		if err := r.ParseMultipartForm(1024); err != nil {
			t.Fatal(err)
		}
		defer r.MultipartForm.RemoveAll()
		got := snapshot(r, limit)
		if !strings.Contains(got, "sample") || !strings.Contains(got, "test.txt") || !strings.Contains(got, `"size":7`) || strings.Contains(got, "private") {
			t.Fatal(got)
		}
		f, _, err := r.FormFile("upload")
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(f)
		f.Close()
		if err != nil || string(b) != "private" || r.PostForm.Get("label") != "sample" {
			t.Fatal("upload changed")
		}
	}
}
