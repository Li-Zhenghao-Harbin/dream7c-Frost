//go:build windows

package main

import (
	"sort"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 系统字体枚举：走 GDI 的 EnumFontFamiliesExW，拿到控制面板里能看到的字族名，
// 而不是硬编码一份名单 —— 用户装了思源、霞鹜之类的字体也能直接选到。

var (
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	user32 = windows.NewLazySystemDLL("user32.dll")

	procEnumFontFamiliesExW = gdi32.NewProc("EnumFontFamiliesExW")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
)

// logFontW 对应 Win32 的 LOGFONTW。
type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

const defaultCharset = 1

var (
	fontOnce  sync.Once
	fontCache []string
)

func fontChoices() []string {
	fontOnce.Do(func() {
		fontCache = enumerateFonts()
		if len(fontCache) == 0 {
			fontCache = fallbackFonts()
		}
	})
	out := make([]string, len(fontCache))
	copy(out, fontCache)
	return out
}

func enumerateFonts() []string {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, hdc)

	var lf logFontW
	lf.CharSet = defaultCharset

	seen := make(map[string]struct{}, 256)
	names := make([]string, 0, 256)

	cb := windows.NewCallback(func(elf *logFontW, _ uintptr, _ uintptr, _ uintptr) uintptr {
		if elf == nil {
			return 1
		}
		name := strings.TrimSpace(windows.UTF16ToString(elf.FaceName[:]))
		// 「@宋体」这类竖排字体族在普通排版里没用，跳过。
		if name == "" || strings.HasPrefix(name, "@") {
			return 1
		}
		key := strings.ToLower(name)
		if _, dup := seen[key]; dup {
			return 1
		}
		seen[key] = struct{}{}
		names = append(names, name)
		return 1
	})

	procEnumFontFamiliesExW.Call(hdc, uintptr(unsafe.Pointer(&lf)), cb, 0, 0)

	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return names
}

// fallbackFonts 是枚举失败时的兜底，按 Windows 自带字体挑的常用项。
func fallbackFonts() []string {
	return []string{
		"Microsoft YaHei UI", "微软雅黑", "宋体", "等线", "楷体", "仿宋", "黑体",
		"Segoe UI", "Georgia", "Times New Roman", "Consolas", "Arial",
	}
}
