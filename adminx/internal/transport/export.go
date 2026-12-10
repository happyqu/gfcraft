package transport

import (
	"fmt"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/happyqu/gfcraft/adminx/internal/pageconfig"
	"github.com/happyqu/gfcraft/utils/exception"
)

func writeExportResult(request *ghttp.Request, result *pageconfig.ExportResult) error {
	if result == nil {
		return nil
	}
	if result.Cleanup != nil {
		defer result.Cleanup()
	}

	var (
		reader   = result.Reader
		file     *os.File
		filename = strings.TrimSpace(result.Filename)
	)

	if reader == nil && result.Path != "" {
		var err error
		file, err = os.Open(result.Path)
		if err != nil {
			return err
		}
		defer file.Close()
		reader = file
		if filename == "" {
			filename = filepath.Base(result.Path)
		}
	}
	if reader == nil {
		return exception.Error("自定义导出未返回文件内容")
	}
	if filename == "" {
		filename = fmt.Sprintf("export_%s", time.Now().Format("20060102150405"))
	}

	contentType := strings.TrimSpace(result.ContentType)
	if contentType == "" {
		contentType = contentTypeByFilename(filename)
	}
	request.Response.Header().Set("Content-Type", contentType)
	request.Response.Header().Set("Content-Disposition", exportContentDisposition(filename))
	request.Response.Header().Set("Cache-Control", "no-store")

	if _, err := io.Copy(request.Response.Writer, reader); err != nil {
		return err
	}
	request.Exit()
	return nil
}

func contentTypeByFilename(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext != "" {
		if contentType := mime.TypeByExtension(ext); contentType != "" {
			return contentType
		}
	}
	if ext == ".csv" {
		return "text/csv; charset=utf-8"
	}
	return "application/octet-stream"
}

func exportContentDisposition(filename string) string {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = fmt.Sprintf("export_%s", time.Now().Format("20060102150405"))
	}
	return fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, asciiExportFilename(filename), url.PathEscape(filename))
}

func asciiExportFilename(filename string) string {
	var builder strings.Builder
	for _, item := range filename {
		if item >= 32 && item <= 126 && item != '"' && item != '\\' {
			builder.WriteRune(item)
			continue
		}
		builder.WriteByte('_')
	}
	return builder.String()
}
