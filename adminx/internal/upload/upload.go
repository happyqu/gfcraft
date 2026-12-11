package upload

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/encoding/gbase64"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/happyqu/gfcraft/storage"
	"github.com/happyqu/gfcraft/utils/exception"
)

type UploadReq struct {
	Name string `json:"name"`
	Data string `json:"data"`
	Type string `json:"type"`
}

type UploadRes struct {
	Ref string `json:"ref"`
	URL string `json:"url"`
}

type DeleteUploadReq struct {
	Ref string `json:"ref"`
}

type DeleteUploadRes struct{}

type uploadResourceContextKey struct{}

// 上传文件按资源隔离，删除时必须匹配当前资源目录。
const resourceUploadRoot = "upload/resources"

// 这些扩展名会被浏览器当作可执行内容或主动文档打开，不能放入同源公开附件目录。
var blockedUploadExt = map[string]bool{
	".asp": true, ".aspx": true, ".bash": true, ".bat": true, ".cgi": true,
	".cmd": true, ".com": true, ".css": true, ".dll": true, ".exe": true,
	".htm": true, ".html": true, ".jar": true, ".js": true, ".jsp": true,
	".mjs": true, ".php": true, ".phtml": true, ".pl": true, ".ps1": true,
	".py": true, ".rb": true, ".scr": true, ".sh": true, ".svg": true,
	".war": true, ".xhtml": true, ".xml": true, ".xsl": true, ".xslt": true,
	".zsh": true,
}

// WithUploadResource binds a server-declared resource key to uploads and removal.
// 资源标识必须由后端声明，不能使用客户端输入。
func WithUploadResource(ctx context.Context, resource string) context.Context {
	return context.WithValue(ctx, uploadResourceContextKey{}, resource)
}

func uploadResourcePrefix(ctx context.Context) (string, error) {
	resource, bound := ctx.Value(uploadResourceContextKey{}).(string)
	if !bound {
		return "", exception.Error("未绑定上传资源")
	}
	parts := strings.Split(resource, ":")
	for i, part := range parts {
		if part == "" {
			return "", exception.Error("上传资源标识不能为空")
		}
		var encoded strings.Builder
		for _, b := range []byte(part) {
			if b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '-' || b == '_' {
				encoded.WriteByte(b)
			} else {
				// Encode uppercase too: resource identities must remain distinct
				// on case-insensitive filesystems such as Windows.
				encoded.WriteByte('~')
				encoded.WriteString(hex.EncodeToString([]byte{b}))
			}
		}
		// Avoid reserved Windows device names, including CON and COM1.
		value := encoded.String()
		if value == "con" || value == "prn" || value == "aux" || value == "nul" ||
			(len(value) == 4 && (strings.HasPrefix(value, "com") || strings.HasPrefix(value, "lpt")) && value[3] >= '1' && value[3] <= '9') {
			value = "~" + hex.EncodeToString([]byte(part))
		}
		parts[i] = value
	}
	return resourceUploadRoot + "/" + strings.Join(parts, "/"), nil
}

// ResourcePrefix 返回当前上传上下文对应的资源目录前缀。
func ResourcePrefix(ctx context.Context) (string, error) {
	return uploadResourcePrefix(ctx)
}

// UploadForResource is the attachment endpoint for a server-declared resource.
func UploadForResource(request *ghttp.Request, resource string) (*UploadRes, error) {
	return uploadWithContext(WithUploadResource(request.Context(), resource), request)
}

func uploadWithContext(ctx context.Context, request *ghttp.Request) (*UploadRes, error) {
	var req UploadReq
	if err := request.Parse(&req); err != nil {
		return nil, err
	}
	if req.Data == "" {
		return nil, exception.Error("请选择上传文件")
	}

	path, err := SaveUploadBase64(ctx, req.Type, req.Name, req.Data)
	if err != nil {
		return nil, err
	}
	url, err := UploadURL(ctx, path)
	if err != nil {
		return nil, err
	}
	return &UploadRes{Ref: path, URL: url}, nil
}

// DeleteUpload 删除业务已授权清理的文件，并校验当前资源的磁盘和目录。
func DeleteUpload(ctx context.Context, req *DeleteUploadReq) (*DeleteUploadRes, error) {
	if err := deleteUpload(ctx, req.Ref); err != nil {
		return nil, err
	}
	return &DeleteUploadRes{}, nil
}

func SaveUploadBase64(ctx context.Context, kind, name, value string) (string, error) {
	uploadKind := normalizeUploadKind(kind)
	data, ext, err := decodeUploadBase64(value, name)
	if err != nil {
		return "", err
	}
	return saveUploadBytes(ctx, uploadKind, data, ext)
}

func SaveUploadFile(ctx context.Context, kind string, file *ghttp.UploadFile) (string, error) {
	if file == nil {
		return "", exception.Error("请选择上传文件")
	}
	uploadKind := normalizeUploadKind(kind)
	ext := strings.ToLower(gfile.Ext(file.Filename))
	if err := validateUploadExt(ext); err != nil {
		return "", err
	}
	if uploadKind == "image" && !isImageExt(ext) {
		return "", exception.Error("仅支持上传图片文件")
	}
	if err := validateUploadSize(ctx, file.Size); err != nil {
		return "", err
	}
	relativeDir, err := resolveUploadDir(ctx, uploadKind)
	if err != nil {
		return "", err
	}
	source, err := file.Open()
	if err != nil {
		return "", err
	}
	defer source.Close()
	data, err := io.ReadAll(source)
	if err != nil {
		return "", err
	}
	if uploadKind == "image" {
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", exception.Error("图片内容无效")
		}
	}
	filename := strings.ToLower(time.Now().Format("150405") + grand.S(8) + ext)
	return saveUploadStream(ctx, relativeDir, filename, bytes.NewReader(data), int64(len(data)))
}

func deleteUpload(ctx context.Context, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return exception.Error("缺少文件地址")
	}
	ref, err := storage.ParseStoredRef(ctx, value, storage.UploadDiskName(ctx))
	if err != nil {
		return err
	}
	if !isAllowedUploadRef(ctx, ref) {
		return exception.Error("文件地址不允许删除")
	}
	disk, err := storage.DiskFor(ctx, ref.Disk)
	if err != nil {
		return err
	}
	if err := disk.Delete(ctx, ref.Path); err != nil && !errors.Is(err, storage.ErrNotFound) {
		return err
	}
	return nil
}

func saveUploadBytes(ctx context.Context, kind string, data []byte, ext string) (string, error) {
	if err := validateUploadExt(ext); err != nil {
		return "", err
	}
	if kind == "image" && !isImageExt(ext) {
		return "", exception.Error("仅支持上传图片文件")
	}
	if err := validateUploadSize(ctx, int64(len(data))); err != nil {
		return "", err
	}
	if kind == "image" {
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", exception.Error("图片内容无效")
		}
	}
	relativeDir, err := resolveUploadDir(ctx, kind)
	if err != nil {
		return "", err
	}
	filename := strings.ToLower(time.Now().Format("150405") + grand.S(8) + ext)
	return saveUploadStream(ctx, relativeDir, filename, bytes.NewReader(data), int64(len(data)))
}

func saveUploadStream(ctx context.Context, relativeDir, filename string, source io.Reader, size int64, opts ...storage.PutOption) (string, error) {
	disk, err := storage.DiskFor(ctx, storage.UploadDiskName(ctx))
	if err != nil {
		return "", err
	}
	name := relativeDir + "/" + strings.ToLower(filepath.Base(filename))
	if _, err := normalizeUploadPath(name); err != nil {
		return "", err
	}
	ref, err := disk.Ref(name)
	if err != nil {
		return "", err
	}
	storedRef, err := storage.FormatRef(ctx, ref)
	if err != nil {
		return "", err
	}
	opts = append(opts, storage.ContentLength(size))
	if err := disk.Put(ctx, ref.Path, source, opts...); err != nil {
		return "", err
	}
	return storedRef, nil
}

func validateUploadSize(ctx context.Context, size int64) error {
	maxSize := g.Cfg().MustGet(ctx, "adminx.upload.maxFileSize", 20*1024*1024).Int64()
	if size <= 0 || size > maxSize {
		return exception.Error("上传文件为空或超过大小限制")
	}
	return nil
}

func resolveUploadDir(ctx context.Context, kind string) (string, error) {
	prefix, err := uploadResourcePrefix(ctx)
	if err != nil {
		return "", err
	}
	relativeDir := prefix + "/" + kind + "s/" + time.Now().Format("20060102")
	if _, err := normalizeUploadPath(relativeDir); err != nil {
		return "", exception.Error("上传目录配置不能为空")
	}
	return relativeDir, nil
}

func UploadURL(ctx context.Context, value string) (string, error) {
	diskCtx := storage.WithDisk(ctx, storage.UploadDiskName(ctx))
	return storage.ResolveURL(diskCtx, value)
}

func UploadView(ctx context.Context, value string) (*storage.FileView, error) {
	if value == "" {
		return nil, nil
	}
	url, err := UploadURL(ctx, value)
	if err != nil {
		return nil, err
	}
	return &storage.FileView{Ref: value, URL: url}, nil
}

func NormalizeUploadRef(ctx context.Context, value any) (any, error) {
	switch typed := value.(type) {
	case string:
		return normalizeUploadPathString(ctx, typed)
	case map[string]any:
		ref, exists := typed["ref"]
		if !exists {
			return nil, exception.Error("文件引用不能为空")
		}
		return normalizeUploadPathString(ctx, gconv.String(ref))
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			normalized, err := NormalizeUploadRef(ctx, item)
			if err != nil {
				return nil, err
			}
			result = append(result, normalized)
		}
		return result, nil
	default:
		return nil, exception.Error("文件引用格式错误")
	}
}

func normalizeUploadPathString(ctx context.Context, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	ref, err := storage.ParseStoredRef(ctx, value, storage.UploadDiskName(ctx))
	if err != nil {
		return "", err
	}
	if !isAllowedUploadRef(ctx, ref) {
		return "", exception.Error("文件引用不属于当前资源或上传磁盘")
	}
	return storage.FormatRef(ctx, ref)
}

func normalizeUploadPath(value string) (string, error) {
	return storage.NormalizePath(value)
}

func normalizeUploadKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "file":
		return "file"
	default:
		return "image"
	}
}

// 上传引用必须同时属于当前服务端配置的上传磁盘和资源目录。
// storage.WithDisk 可由业务代码显式覆盖磁盘配置，不能由客户端引用决定。
func isAllowedUploadRef(ctx context.Context, ref storage.Ref) bool {
	return ref.Disk == storage.UploadDiskName(ctx) && isAllowedUploadPath(ctx, ref.Path)
}

func isAllowedUploadPath(ctx context.Context, relativePath string) bool {
	prefix, err := uploadResourcePrefix(ctx)
	if err != nil {
		return false
	}
	for _, kind := range []string{"images", "files"} {
		if strings.HasPrefix(relativePath, prefix+"/"+kind+"/") {
			// 固定日期和文件名层级，避免资源标识与上级资源目录重叠。
			tail := strings.TrimPrefix(relativePath, prefix+"/"+kind+"/")
			parts := strings.Split(tail, "/")
			if len(parts) == 2 && parts[1] != "" {
				_, err := time.Parse("20060102", parts[0])
				return err == nil
			}
		}
	}
	return false
}

func decodeUploadBase64(value, name string) ([]byte, string, error) {
	payload := value
	ext := strings.ToLower(gfile.Ext(name))
	if index := strings.Index(value, ","); strings.HasPrefix(value, "data:") && index >= 0 {
		ext = extFromDataURL(value[:index], ext)
		payload = value[index+1:]
	}
	data, err := gbase64.DecodeString(payload)
	if err != nil {
		return nil, "", exception.Error("上传文件内容格式错误")
	}
	if ext == "" {
		ext = ".bin"
	}
	return data, ext, nil
}

func extFromDataURL(header, fallback string) string {
	switch {
	case strings.Contains(header, "image/jpeg"):
		return ".jpg"
	case strings.Contains(header, "image/png"):
		return ".png"
	case strings.Contains(header, "image/gif"):
		return ".gif"
	case strings.Contains(header, "image/webp"):
		return ".webp"
	case strings.Contains(header, "image/bmp"):
		return ".bmp"
	case strings.Contains(header, "image/svg+xml"):
		return ".svg"
	case strings.Contains(header, "application/pdf"):
		return ".pdf"
	case strings.Contains(header, "application/zip"):
		return ".zip"
	case strings.Contains(header, "text/csv"):
		return ".csv"
	case strings.Contains(header, "text/plain"):
		return ".txt"
	case strings.Contains(header, "application/json"):
		return ".json"
	case strings.Contains(header, "application/msword"):
		return ".doc"
	case strings.Contains(header, "application/vnd.openxmlformats-officedocument.wordprocessingml.document"):
		return ".docx"
	case strings.Contains(header, "application/vnd.ms-excel"):
		return ".xls"
	case strings.Contains(header, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"):
		return ".xlsx"
	default:
		return fallback
	}
}

func isImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return true
	default:
		return false
	}
}

func validateUploadExt(ext string) error {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if blockedUploadExt[ext] {
		return exception.Error("不允许上传该类型文件")
	}
	return nil
}

func isBase64UploadValue(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, "data:") && strings.Contains(value, ";base64,")
}
