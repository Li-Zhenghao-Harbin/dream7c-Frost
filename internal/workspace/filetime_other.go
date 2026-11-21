//go:build !windows

package workspace

import (
	"os"
	"time"
)

// createdTime 在非 Windows 上退化为 ModTime（syscall.Stat_t 字段名各平台不同）。
func createdTime(info os.FileInfo) time.Time {
	return info.ModTime()
}
