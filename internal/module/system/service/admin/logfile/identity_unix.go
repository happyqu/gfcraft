//go:build unix

package logfile

import (
	"fmt"
	"os"
	"syscall"
)

func fileID(_ *os.File, info os.FileInfo) string {
	stat := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino)
}
