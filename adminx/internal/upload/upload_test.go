package upload

import (
	"context"
	"encoding/base64"
	"testing"
)

func TestDecodeUploadBase64UsesDataURLMimeExtension(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString([]byte("hello"))
	data, ext, err := decodeUploadBase64("data:image/png;base64,"+payload, "fallback.jpg")
	if err != nil {
		t.Fatalf("decodeUploadBase64() error = %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("data = %q, want hello", string(data))
	}
	if ext != ".png" {
		t.Fatalf("ext = %q, want .png", ext)
	}
}

func TestSaveUploadBytesRejectsNonImageForImageKind(t *testing.T) {
	if _, err := saveUploadBytes(context.Background(), "image", []byte("hello"), ".txt"); err == nil {
		t.Fatalf("saveUploadBytes() error = nil, want image type error")
	}
}

func TestSaveUploadBytesRejectsActiveContentExtensions(t *testing.T) {
	for _, ext := range []string{".html", ".svg", ".js", ".xml"} {
		if _, err := saveUploadBytes(context.Background(), "file", []byte("content"), ext); err == nil {
			t.Fatalf("saveUploadBytes() accepted %s", ext)
		}
	}
}

func TestDeleteUploadRejectsURLAndBase64(t *testing.T) {
	ctx := WithUploadResource(context.Background(), "test:media")
	for _, value := range []string{
		"data:image/png;base64,aGVsbG8=",
		"/upload/resources/test/media/images/20261209/a.png",
		"https://example.com/upload/resources/test/media/images/20261209/a.png",
	} {
		if err := deleteUpload(ctx, value); err == nil {
			t.Fatalf("deleteUpload() accepted legacy value %q", value)
		}
	}
}
