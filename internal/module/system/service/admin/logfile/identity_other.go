//go:build !unix && !windows

package logfile

import "os"

// 无可用文件编号时仅比较内容前缀。
func fileID(*os.File, os.FileInfo) string { return "" }
