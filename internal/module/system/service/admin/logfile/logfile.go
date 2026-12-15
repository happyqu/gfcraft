package logfile

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/happyqu/gfcraft/utils/exception"
)

const (
	pageBytes    = 128 * 1024
	lineBoundary = 4 * 1024
)

type File struct {
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modifiedAt"`
}

type Listing struct {
	Configured bool   `json:"configured"`
	Files      []File `json:"files"`
}

type Page struct {
	Generation string `json:"generation,omitempty"`
	Content    string `json:"content"`
	Start      int64  `json:"start"`
	End        int64  `json:"end"`
}

func Directory(ctx context.Context) (string, error) {
	value, err := g.Cfg().Get(ctx, "logger.path", "")
	if err != nil {
		return "", err
	}
	return value.String(), nil
}

func List(directory string) (*Listing, error) {
	result := &Listing{Configured: directory != "", Files: []File{}}
	if !result.Configured {
		return result, nil
	}
	root, err := os.OpenRoot(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, exception.Error("无法读取日志目录")
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, exception.Error("无法读取日志目录")
	}
	for _, entry := range entries {
		if !validName(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() {
			result.Files = append(result.Files, File{entry.Name(), info.Size(), info.ModTime()})
		}
	}
	sort.SliceStable(result.Files, func(i, j int) bool {
		return result.Files[i].ModifiedAt.After(result.Files[j].ModifiedAt)
	})
	return result, nil
}

func Read(directory, name string, before *int64) (*Page, error) {
	if !validName(name) || (before != nil && *before < 0) {
		return nil, exception.Error("日志文件名或读取位置无效", 400)
	}
	if directory == "" {
		return nil, exception.Error("尚未配置日志目录", 404)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, logFileError(err)
	}
	defer root.Close()

	info, err := root.Lstat(name)
	if err != nil {
		return nil, logFileError(err)
	}
	if !info.Mode().IsRegular() {
		return nil, logFileError(fs.ErrNotExist)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, logFileError(err)
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, logFileError(err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, logFileError(fs.ErrNotExist)
	}
	end := opened.Size()
	if before != nil {
		if *before > end {
			return nil, exception.Error("日志文件已变化，请刷新", 409)
		}
		end = *before
	}
	page, err := readPage(file, end)
	if err != nil || opened.Size() <= pageBytes {
		return page, err
	}
	// 跨页时校验文件身份和固定前缀。正常追加不会改变指纹，截断重写则可能复用文件身份。
	var prefix [4096]byte
	if _, err := file.ReadAt(prefix[:], 0); err != nil {
		return nil, exception.Error("日志文件已变化，请刷新", 409)
	}
	hash := sha256.New()
	hash.Write(prefix[:])
	hash.Write([]byte(fileID(file, opened)))
	page.Generation = fmt.Sprintf("%x", hash.Sum(nil)[:16])
	return page, nil
}

type DeleteResult struct {
	Deleted int `json:"deleted"`
	Failed  int `json:"failed"`
}

func Delete(directory, name string) (*DeleteResult, error) {
	if !validName(name) {
		return nil, exception.Error("日志文件名无效", 400)
	}
	if directory == "" {
		return nil, exception.Error("尚未配置日志目录", 404)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, logFileError(err)
	}
	defer root.Close()
	if err := removeRegular(root, name); err != nil {
		return nil, err
	}
	return &DeleteResult{Deleted: 1}, nil
}

func DeleteAll(directory string) (*DeleteResult, error) {
	if directory == "" {
		return nil, exception.Error("尚未配置日志目录", 404)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, logFileError(err)
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, exception.Error("无法读取日志目录")
	}
	result := &DeleteResult{}
	for _, entry := range entries {
		if !validName(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		if err := removeRegular(root, entry.Name()); err != nil {
			result.Failed++
		} else {
			result.Deleted++
		}
	}
	return result, nil
}

func removeRegular(root *os.Root, name string) error {
	info, err := root.Lstat(name)
	if err != nil {
		return logFileError(err)
	}
	if !info.Mode().IsRegular() {
		return logFileError(fs.ErrNotExist)
	}
	if err := root.Remove(name); err != nil {
		return exception.Error("无法删除日志文件，请检查文件占用或目录权限")
	}
	return nil
}

func validName(name string) bool {
	return fs.ValidPath(name) && !strings.ContainsAny(name, "/\\:\x00") &&
		strings.EqualFold(filepath.Ext(name), ".log")
}

func logFileError(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return exception.Error("日志文件不存在", 404)
	}
	return exception.Error("无法读取日志文件")
}

func readPage(file io.ReaderAt, end int64) (*Page, error) {
	start := max(0, end-pageBytes)
	readFrom := max(0, start-1)
	data := make([]byte, end-readFrom)
	if _, err := file.ReadAt(data, readFrom); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, exception.Error("日志文件已变化，请刷新", 409)
		}
		return nil, logFileError(err)
	}
	if start > 0 {
		previous := data[0]
		data = data[1:]
		if previous != '\n' {
			// 优先从完整行开始，超长行则保留分段并避开 UTF-8 字符中间。
			lineEnd := bytes.IndexByte(data[:min(lineBoundary, len(data))], '\n')
			skip := lineEnd + 1
			if lineEnd < 0 {
				for skip < min(utf8.UTFMax-1, len(data)) && !utf8.RuneStart(data[skip]) {
					skip++
				}
			}
			start += int64(skip)
			data = data[skip:]
		}
	}
	return &Page{Content: strings.ToValidUTF8(string(data), "\uFFFD"), Start: start, End: end}, nil
}
