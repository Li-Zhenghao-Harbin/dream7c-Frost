//go:build windows

package workspace

import (
	"os"
	"syscall"
	"time"
)

// createdTime 读 Windows 的 CreationTime；拿不到时退回 ModTime。
func createdTime(info os.FileInfo) time.Time {
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok && data != nil {
		return time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}
