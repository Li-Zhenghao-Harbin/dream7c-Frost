// Package workspace 管理「一个目录里的 .txt 文件」这件事本身。
package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"frost/internal/model"
	"frost/internal/textio"
)

// Ext 是工作目录唯一认的扩展名。
const Ext = ".txt"

var reservedNames = map[string]struct{}{
	"con": {}, "prn": {}, "aux": {}, "nul": {},
	"com1": {}, "com2": {}, "com3": {}, "com4": {}, "com5": {}, "com6": {}, "com7": {}, "com8": {}, "com9": {},
	"lpt1": {}, "lpt2": {}, "lpt3": {}, "lpt4": {}, "lpt5": {}, "lpt6": {}, "lpt7": {}, "lpt8": {}, "lpt9": {},
}

// List 返回目录第一层的 .txt 文件，按名称忽略大小写升序。
func List(folder string) ([]model.FileEntry, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("工作目录不存在: %s", folder)
		}
		return nil, fmt.Errorf("无法读取工作目录: %w", err)
	}

	files := make([]model.FileEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), Ext) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, toEntry(info, folder))
	}

	sort.Slice(files, func(i, j int) bool {
		a, b := strings.ToLower(files[i].Name), strings.ToLower(files[j].Name)
		if a == b {
			return files[i].Name < files[j].Name
		}
		return a < b
	})
	return files, nil
}

// SanitizeName 把用户输入变成合法主名（不含扩展名）。
func SanitizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if len(name) >= len(Ext) && strings.EqualFold(name[len(name)-len(Ext):], Ext) {
		name = name[:len(name)-len(Ext)]
	}
	name = strings.TrimRight(name, " .")
	if name == "" {
		return "", fmt.Errorf("标题不能为空")
	}
	if utf8.RuneCountInString(name) > 120 {
		return "", fmt.Errorf("标题过长（最多 120 个字符）")
	}
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return "", fmt.Errorf("标题不能包含 %q", string(r))
		}
	}
	if _, bad := reservedNames[strings.ToLower(name)]; bad {
		return "", fmt.Errorf("%q 是系统保留名称", name)
	}
	return name, nil
}

// PathFor 返回「目录\主名.txt」。
func PathFor(folder, name string) string {
	return filepath.Join(folder, name+Ext)
}

// Create 在工作目录新建一个文件；同名时直接报错，不静默覆盖。
func Create(folder, rawName, content string) (model.Document, error) {
	name, err := SanitizeName(rawName)
	if err != nil {
		return model.Document{}, err
	}
	path := PathFor(folder, name)
	if _, err := os.Stat(path); err == nil {
		return model.Document{}, fmt.Errorf("已存在同名文件：%s", name+Ext)
	}
	if err := textio.WriteText(path, content, textio.UTF8); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

// Import 把外部 .txt 的内容复制进工作目录，沿用源文件名。
func Import(folder, srcPath string) (model.Document, error) {
	if !strings.EqualFold(filepath.Ext(srcPath), Ext) {
		return model.Document{}, fmt.Errorf("只能导入 .txt 文件")
	}
	content, _, err := textio.Read(srcPath)
	if err != nil {
		return model.Document{}, err
	}
	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	return Create(folder, base, content)
}

// Rename 只改主名；目标已存在时失败。
func Rename(oldPath, rawName string) (model.Document, error) {
	name, err := SanitizeName(rawName)
	if err != nil {
		return model.Document{}, err
	}
	folder := filepath.Dir(oldPath)
	target := PathFor(folder, name)
	if strings.EqualFold(target, oldPath) {
		return Read(oldPath)
	}
	if _, err := os.Stat(target); err == nil {
		return model.Document{}, fmt.Errorf("已存在同名文件：%s", name+Ext)
	}
	if err := os.Rename(oldPath, target); err != nil {
		return model.Document{}, fmt.Errorf("重命名失败: %w", err)
	}
	return Read(target)
}

// Delete 删除文件；不存在视为已删除。
func Delete(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除失败: %w", err)
	}
	return nil
}

// Duplicate 生成「名称 - 副本.txt」，重名时递增序号。
func Duplicate(path string) (model.Document, error) {
	content, codec, err := textio.Read(path)
	if err != nil {
		return model.Document{}, err
	}
	folder := filepath.Dir(path)
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	candidate := base + " - 副本"
	for i := 2; ; i++ {
		if _, err := os.Stat(PathFor(folder, candidate)); os.IsNotExist(err) {
			break
		}
		candidate = fmt.Sprintf("%s - 副本 (%d)", base, i)
	}

	target := PathFor(folder, candidate)
	if err := textio.WriteText(target, content, codec); err != nil {
		return model.Document{}, err
	}
	return Read(target)
}

// Read 读取工作目录里的文件（编码自动识别）。
func Read(path string) (model.Document, error) {
	content, codec, err := textio.Read(path)
	if err != nil {
		return model.Document{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return model.Document{}, fmt.Errorf("无法读取文件信息: %w", err)
	}
	return model.Document{
		Name:     strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		Path:     path,
		Content:  content,
		Encoding: codec.Name,
		Size:     info.Size(),
		Created:  createdTime(info).Format("2006-01-02 15:04:05"),
		Modified: info.ModTime().Format("2006-01-02 15:04:05"),
	}, nil
}

// Write 保存文档，沿用原编码。
func Write(path, content string, codecName string) (model.Document, error) {
	codec := codecByName(codecName)
	if err := textio.WriteText(path, content, codec); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

// SaveAs 写到一个新路径（另存为），编码沿用来源。
func SaveAs(path, content, codecName string) (model.Document, error) {
	if !strings.EqualFold(filepath.Ext(path), Ext) {
		path += Ext
	}
	codec := codecByName(codecName)
	if err := textio.WriteText(path, content, codec); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

func toEntry(info os.FileInfo, folder string) model.FileEntry {
	return model.FileEntry{
		Name:     strings.TrimSuffix(info.Name(), filepath.Ext(info.Name())),
		Path:     filepath.Join(folder, info.Name()),
		Size:     info.Size(),
		Created:  createdTime(info).Format("2006-01-02 15:04:05"),
		Modified: info.ModTime().Format("2006-01-02 15:04:05"),
	}
}

func codecByName(name string) textio.Codec {
	switch strings.ToUpper(strings.ReplaceAll(name, " ", "")) {
	case "UTF-8BOM":
		return textio.UTF8BOM
	case "UTF-16LE":
		return textio.UTF16LE
	case "UTF-16BE":
		return textio.UTF16BE
	case "GB18030", "GBK", "ANSI":
		return textio.GB18030
	default:
		return textio.UTF8
	}
}

// IsTextFile 判断扩展名是否属于本应用认的文本文件。
func IsTextFile(name string) bool {
	return strings.EqualFold(filepath.Ext(name), Ext)
}

// TrimName 去掉扩展名，用于展示。
func TrimName(name string) string {
	return strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
}

// ContainsInvalidRune 供前端提示用：返回第一个非法字符。
func ContainsInvalidRune(name string) (rune, bool) {
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) || unicode.Is(unicode.Cf, r) {
			return r, true
		}
	}
	return 0, false
}
