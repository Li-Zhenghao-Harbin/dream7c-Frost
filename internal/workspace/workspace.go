// Package workspace 管理「一个目录里的文件」这件事本身。
package workspace

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"frost/internal/model"
	"frost/internal/textio"
)

// Ext 是新建文件与另存为时补的默认扩展名；已有文件按自己的扩展名保存。
const Ext = ".txt"

// 目录扫描上限：侧栏是给人看的，太深或太多的目录只展示前一部分。
const (
	MaxDepth = 8
	MaxFiles = 5000
)

var reservedNames = map[string]struct{}{
	"con": {}, "prn": {}, "aux": {}, "nul": {},
	"com1": {}, "com2": {}, "com3": {}, "com4": {}, "com5": {}, "com6": {}, "com7": {}, "com8": {}, "com9": {},
	"lpt1": {}, "lpt2": {}, "lpt3": {}, "lpt4": {}, "lpt5": {}, "lpt6": {}, "lpt7": {}, "lpt8": {}, "lpt9": {},
}

// List 返回工作目录及其子目录里的全部文件，按相对路径升序。
// 隐藏项（点开头，含落盘用的 .frost-*.tmp）整枝跳过；目录层级本身由前端按路径还原。
func List(folder string) ([]model.FileEntry, error) {
	root := filepath.Clean(folder)
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("工作目录不存在: %s", folder)
		}
		return nil, fmt.Errorf("无法读取工作目录: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("工作目录不是文件夹: %s", folder)
	}

	files := make([]model.FileEntry, 0, 64)
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			return nil // 单个子目录读不了就跳过，不打断整棵树
		}
		if path == root {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if relativeDepth(root, path) >= MaxDepth {
				return fs.SkipDir
			}
			return nil
		}
		fileInfo, infoErr := entry.Info()
		if infoErr != nil {
			return nil
		}
		files = append(files, toEntry(fileInfo, filepath.Dir(path)))
		if len(files) >= MaxFiles {
			return fs.SkipAll
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("无法读取工作目录: %w", walkErr)
	}

	sort.Slice(files, func(i, j int) bool {
		a, b := relativeKey(root, files[i].Path), relativeKey(root, files[j].Path)
		if a == b {
			return files[i].Path < files[j].Path
		}
		return a < b
	})
	return files, nil
}

// ListFolders 返回工作目录下所有子目录的绝对路径（不含根、跳过隐藏目录与过深层级）。
// 前端据此还原出空文件夹，避免「新建了文件夹却看不见」。
func ListFolders(folder string) ([]string, error) {
	root := filepath.Clean(folder)
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("工作目录不存在: %s", folder)
		}
		return nil, fmt.Errorf("无法读取工作目录: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("工作目录不是文件夹: %s", folder)
	}

	dirs := make([]string, 0, 32)
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			return nil
		}
		if path == root || !entry.IsDir() {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			return fs.SkipDir
		}
		if relativeDepth(root, path) >= MaxDepth {
			return fs.SkipDir
		}
		dirs = append(dirs, path)
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("无法读取工作目录: %w", walkErr)
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i]) < strings.ToLower(dirs[j])
	})
	return dirs, nil
}

func relativeDepth(root, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == "" {
		return 0
	}
	return len(strings.Split(rel, string(filepath.Separator)))
}

func relativeKey(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return strings.ToLower(path)
	}
	return strings.ToLower(rel)
}

// SplitName 把文件名拆成主名与小写扩展名（含点）。
// 以点开头的隐藏文件（.gitignore）整体算主名，不把点后面的部分当扩展名。
func SplitName(name string) (stem, ext string) {
	base := filepath.Base(name)
	raw := filepath.Ext(base)
	stem = strings.TrimSuffix(base, raw)
	if stem == "" {
		return base, ""
	}
	return stem, strings.ToLower(raw)
}

// SanitizeName 把用户输入变成合法主名（不含扩展名）。
func SanitizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if len(name) >= len(Ext) && strings.EqualFold(name[len(name)-len(Ext):], Ext) {
		name = name[:len(name)-len(Ext)]
	}
	return checkName(name)
}

// SanitizeFolderName 校验文件夹名：不剥离扩展名，其余规则与文件名一致。
func SanitizeFolderName(raw string) (string, error) {
	return checkName(strings.TrimSpace(raw))
}

// SanitizeFileName 校验完整文件名（含扩展名）：重命名时后缀也能一起改。
func SanitizeFileName(raw string) (string, error) {
	return checkName(strings.TrimSpace(raw))
}

// checkName 是文件名与文件夹名共用的规则：去尾部空格与点、拒绝非法字符与系统保留名。
func checkName(raw string) (string, error) {
	name := strings.TrimRight(raw, " .")
	if name == "" {
		return "", fmt.Errorf("名称不能为空")
	}
	if utf8.RuneCountInString(name) > 120 {
		return "", fmt.Errorf("名称过长（最多 120 个字符）")
	}
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return "", fmt.Errorf("名称不能包含 %q", string(r))
		}
	}
	// 保留名按主名判断：con、con.txt、con.md 在 Windows 上一样打不开。
	stem, _ := SplitName(name)
	if _, bad := reservedNames[strings.ToLower(stem)]; bad {
		return "", fmt.Errorf("%q 是系统保留名称", stem)
	}
	return name, nil
}

// CreateFolder 在 parent 下新建子文件夹；重名时报错，让用户换个名字。
func CreateFolder(parent, rawName string) (string, error) {
	name, err := SanitizeFolderName(rawName)
	if err != nil {
		return "", err
	}
	target := filepath.Join(parent, name)
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("已存在同名文件夹：%s", name)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", fmt.Errorf("新建文件夹失败: %w", err)
	}
	return target, nil
}

// RenameFolder 只改目录名；目标已存在时报错。
func RenameFolder(path, rawName string) (string, error) {
	name, err := SanitizeFolderName(rawName)
	if err != nil {
		return "", err
	}
	current := filepath.Clean(path)
	info, err := os.Stat(current)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("文件夹不存在: %s", filepath.Base(current))
	}
	target := filepath.Join(filepath.Dir(current), name)
	if strings.EqualFold(target, current) {
		return current, nil
	}
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("已存在同名文件夹：%s", name)
	}
	if err := os.Rename(current, target); err != nil {
		return "", fmt.Errorf("重命名失败: %w", err)
	}
	return target, nil
}

// maxDuplicateFolderFiles 限制一次复制的文件数，误点整盘资料时不至于卡死。
const maxDuplicateFolderFiles = 10_000

// DuplicateFolder 递归复制整个目录为「名称 - 副本」，重名时递增序号。
// 符号链接不跟随，复制失败时清掉写了一半的目标目录。
func DuplicateFolder(path string) (string, error) {
	current := filepath.Clean(path)
	info, err := os.Stat(current)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("文件夹不存在: %s", filepath.Base(current))
	}
	parent := filepath.Dir(current)
	base := filepath.Base(current)
	target := ""
	for i := 1; i <= 1000; i++ {
		name := base + " - 副本"
		if i > 1 {
			name = fmt.Sprintf("%s - 副本 (%d)", base, i)
		}
		candidate := filepath.Join(parent, name)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			target = candidate
			break
		}
	}
	if target == "" {
		return "", fmt.Errorf("副本名称已用尽: %s", base)
	}

	copied := 0
	walkErr := filepath.WalkDir(current, func(src string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(current, src)
		if err != nil {
			return err
		}
		dst := filepath.Join(target, rel)
		if entry.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		copied++
		if copied > maxDuplicateFolderFiles {
			return fmt.Errorf("文件夹内文件过多（上限 %d 个）", maxDuplicateFolderFiles)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if walkErr != nil {
		_ = os.RemoveAll(target)
		return "", fmt.Errorf("复制文件夹失败: %w", walkErr)
	}
	return target, nil
}

// DeleteFolder 递归删除目录；不存在视为已删除。
func DeleteFolder(path string) error {
	if err := os.RemoveAll(filepath.Clean(path)); err != nil {
		return fmt.Errorf("删除文件夹失败: %w", err)
	}
	return nil
}

// ImportFiles 把窗口外拖进来的文件或文件夹复制到目标目录。
// 重名时自动追加序号；源本来就在目标目录里（或目标在源目录内部）时跳过，
// 避免把文件复制成自己的副本、也避免递归复制。
func ImportFiles(folder string, sources []string) ([]model.FileEntry, error) {
	target := filepath.Clean(folder)
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("目标文件夹不存在: %s", filepath.Base(target))
	}

	imported := make([]model.FileEntry, 0, len(sources))
	for _, raw := range sources {
		src := filepath.Clean(strings.TrimSpace(raw))
		if src == "" {
			continue
		}
		srcInfo, statErr := os.Stat(src)
		if statErr != nil {
			return imported, fmt.Errorf("无法读取 %s: %w", filepath.Base(src), statErr)
		}
		// 目标就在源目录里（或源本身就在目标目录里）时不复制，避免生成自己的副本。
		if sameOrUnder(target, src) || strings.EqualFold(filepath.Dir(src), target) {
			continue
		}

		dst, nameErr := availableCopyName(target, filepath.Base(src), srcInfo.IsDir())
		if nameErr != nil {
			return imported, nameErr
		}
		if srcInfo.IsDir() {
			if err := copyDirInto(src, dst); err != nil {
				return imported, fmt.Errorf("复制 %s 失败: %w", filepath.Base(src), err)
			}
			// 文件夹本身不是文件条目：把里面复制成功的文件逐个返回，供文件栏定位。
			_ = filepath.WalkDir(dst, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil || entry.IsDir() {
					return nil
				}
				if info, infoErr := entry.Info(); infoErr == nil {
					imported = append(imported, toEntry(info, filepath.Dir(path)))
				}
				return nil
			})
			continue
		}
		if err := copyFileInto(src, dst); err != nil {
			return imported, fmt.Errorf("复制 %s 失败: %w", filepath.Base(src), err)
		}
		copied, statErr := os.Stat(dst)
		if statErr != nil {
			continue
		}
		imported = append(imported, toEntry(copied, target))
	}
	return imported, nil
}

// sameOrUnder 判断 child 是否就是 parent 或在 parent 里面（Windows 路径不区分大小写）。
func sameOrUnder(child, parent string) bool {
	c := strings.ToLower(filepath.Clean(child))
	p := strings.ToLower(filepath.Clean(parent))
	return c == p || strings.HasPrefix(c, p+string(filepath.Separator))
}

// availableCopyName 挑一个没被占用的落点：重名时文件名在扩展名前加 « (n)»，文件夹加在末尾。
func availableCopyName(folder, name string, isDir bool) (string, error) {
	candidate := filepath.Join(folder, name)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate, nil
	}
	base, ext := name, ""
	if !isDir {
		base, ext = SplitName(name)
	}
	for i := 2; i <= 10000; i++ {
		candidate = filepath.Join(folder, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("同名文件过多: %s", name)
}

// copyFileInto 按字节复制，图片、压缩包等二进制文件同样能拖进来；写临时文件后 rename。
func copyFileInto(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".frost-import-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}
	if _, err := io.Copy(tmp, in); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// copyDirInto 递归复制目录；符号链接不跟随，失败时清掉写了一半的目标目录。
func copyDirInto(src, dst string) error {
	copied := 0
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		copied++
		if copied > maxDuplicateFolderFiles {
			return fmt.Errorf("文件夹内文件过多（上限 %d 个）", maxDuplicateFolderFiles)
		}
		return copyFileInto(path, out)
	})
	if err != nil {
		_ = os.RemoveAll(dst)
		return err
	}
	return nil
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

// FolderReady 报告工作目录当前是否可用（存在且是文件夹）。
func FolderReady(folder string) bool {
	if strings.TrimSpace(folder) == "" {
		return false
	}
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}

// ResolveFolderCreate 与 ResolveFolder 同样把目录收敛到工作目录内，
// 区别是目标子目录不存在时直接建出来：新建与保存都走这条路，不再弹系统对话框。
func ResolveFolderCreate(root, dir string) (string, error) {
	base := filepath.Clean(root)
	if !FolderReady(base) {
		return "", fmt.Errorf("工作目录不存在: %s", root)
	}
	target := strings.TrimSpace(dir)
	if target == "" {
		return base, nil
	}
	target = filepath.Clean(target)
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return base, nil
	}
	if info, statErr := os.Stat(target); statErr == nil {
		if info.IsDir() {
			return target, nil
		}
		return base, nil
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return base, nil
	}
	return target, nil
}

// ResolveFolder 把前端传来的目录收敛到工作目录内：空值、越界、已消失都回落到工作目录。
func ResolveFolder(root, dir string) string {
	base := filepath.Clean(root)
	target := strings.TrimSpace(dir)
	if target == "" {
		return base
	}
	target = filepath.Clean(target)
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return base
	}
	info, statErr := os.Stat(target)
	if statErr != nil || !info.IsDir() {
		return base
	}
	return target
}

// availableName 在同目录里挑一个没被占用的主名：base、base (2)、base (3)……
func availableName(folder, base string) string {
	candidate := base
	for i := 2; i <= 1000; i++ {
		if _, err := os.Stat(PathFor(folder, candidate)); os.IsNotExist(err) {
			break
		}
		candidate = fmt.Sprintf("%s (%d)", base, i)
	}
	return candidate
}

// CreateNumbered 新建文件，重名时依次追加「 (2)」「 (3)」。
func CreateNumbered(folder, rawBase, content string) (model.Document, error) {
	base, err := SanitizeName(rawBase)
	if err != nil {
		return model.Document{}, err
	}
	return Create(folder, availableName(folder, base), content)
}

// SaveNew 保存一份还没有路径的文档：目录不存在就建出来，重名自动编号。
func SaveNew(folder, rawBase, content, codecName string) (model.Document, error) {
	base, err := SanitizeName(rawBase)
	if err != nil {
		return model.Document{}, err
	}
	path := PathFor(folder, availableName(folder, base))
	if err := textio.WriteText(path, content, codecByName(codecName)); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

// Rename 按完整文件名改名：rawName 里写什么后缀就落什么后缀，扩展名可以一起改。
// 只改大小写也允许；目标已存在时失败。
func Rename(oldPath, rawName string) (model.Document, error) {
	name, err := SanitizeFileName(rawName)
	if err != nil {
		return model.Document{}, err
	}
	target := filepath.Join(filepath.Dir(oldPath), name)
	if target == oldPath {
		return ReadOrDescribe(oldPath)
	}
	sameFile := strings.EqualFold(target, oldPath)
	if _, err := os.Stat(target); err == nil && !sameFile {
		return model.Document{}, fmt.Errorf("已存在同名文件：%s", name)
	}
	if err := os.Rename(oldPath, target); err != nil {
		return model.Document{}, fmt.Errorf("重命名失败: %w", err)
	}
	return ReadOrDescribe(target)
}

// Move 把文件移到另一个文件夹；重名时在扩展名前追加序号，不覆盖已有文件。
func Move(path, targetDir string) (model.Document, error) {
	target := filepath.Clean(targetDir)
	if info, err := os.Stat(target); err != nil || !info.IsDir() {
		return model.Document{}, fmt.Errorf("目标文件夹不存在: %s", target)
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		return model.Document{}, fmt.Errorf("源文件不存在: %s", filepath.Base(path))
	}
	if strings.EqualFold(filepath.Dir(path), target) {
		return ReadOrDescribe(path)
	}

	base, ext := SplitName(path)
	candidate := base
	for i := 2; i <= 1000; i++ {
		if _, statErr := os.Stat(filepath.Join(target, candidate+ext)); os.IsNotExist(statErr) {
			break
		}
		candidate = fmt.Sprintf("%s (%d)", base, i)
	}

	dst := filepath.Join(target, candidate+ext)
	if err := os.Rename(path, dst); err != nil {
		return model.Document{}, fmt.Errorf("移动失败: %w", err)
	}
	return ReadOrDescribe(dst)
}

// Delete 删除文件；不存在视为已删除。
func Delete(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除失败: %w", err)
	}
	return nil
}

// Duplicate 生成「名称 - 副本.ext」，重名时递增序号。
// 按字节复制，图片等二进制文件同样能复制，也不会改动原编码。
func Duplicate(path string) (model.Document, error) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return model.Document{}, fmt.Errorf("文件不存在: %s", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Document{}, fmt.Errorf("无法读取 %s: %w", filepath.Base(path), err)
	}
	folder := filepath.Dir(path)
	base, ext := SplitName(path)

	candidate := base + " - 副本"
	for i := 2; ; i++ {
		if _, statErr := os.Stat(filepath.Join(folder, candidate+ext)); os.IsNotExist(statErr) {
			break
		}
		candidate = fmt.Sprintf("%s - 副本 (%d)", base, i)
	}

	target := filepath.Join(folder, candidate+ext)
	if err := textio.WriteAtomic(target, data); err != nil {
		return model.Document{}, err
	}
	return ReadOrDescribe(target)
}

// Read 读取文本文件（编码自动识别）。
func Read(path string) (model.Document, error) {
	content, codec, err := textio.Read(path)
	if err != nil {
		return model.Document{}, err
	}
	doc, err := Describe(path)
	if err != nil {
		return model.Document{}, err
	}
	doc.Content = content
	doc.Encoding = codec.Name
	return doc, nil
}

// Describe 只取文件元信息，不读内容：文件栏里的任何文件都能重命名、移动、复制。
func Describe(path string) (model.Document, error) {
	info, err := os.Stat(path)
	if err != nil {
		return model.Document{}, fmt.Errorf("文件不存在: %s", filepath.Base(path))
	}
	if info.IsDir() {
		return model.Document{}, fmt.Errorf("%s 是文件夹", filepath.Base(path))
	}
	name, ext := SplitName(path)
	return model.Document{
		Name:     name,
		Ext:      ext,
		Path:     path,
		Size:     info.Size(),
		Created:  createdTime(info).Format("2006-01-02 15:04:05"),
		Modified: info.ModTime().Format("2006-01-02 15:04:05"),
	}, nil
}

// ReadOrDescribe 优先读内容；二进制文件读不了时退化成只回元信息。
func ReadOrDescribe(path string) (model.Document, error) {
	doc, err := Read(path)
	if err == nil {
		return doc, nil
	}
	if _, statErr := os.Stat(path); statErr != nil {
		return model.Document{}, err
	}
	return Describe(path)
}

// Write 保存文档，沿用原编码。
func Write(path, content string, codecName string) (model.Document, error) {
	codec := codecByName(codecName)
	if err := textio.WriteText(path, content, codec); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

// SaveAs 写到一个新路径（另存为），编码沿用来源；没写扩展名时补默认 .txt。
func SaveAs(path, content, codecName string) (model.Document, error) {
	path = filepath.Clean(path)
	if filepath.Ext(path) == "" {
		path += Ext
	}
	codec := codecByName(codecName)
	if err := textio.WriteText(path, content, codec); err != nil {
		return model.Document{}, err
	}
	return Read(path)
}

func toEntry(info os.FileInfo, folder string) model.FileEntry {
	_, ext := SplitName(info.Name())
	return model.FileEntry{
		Name:     info.Name(),
		Ext:      ext,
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

// ContainsInvalidRune 供前端提示用：返回第一个非法字符。
func ContainsInvalidRune(name string) (rune, bool) {
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) || unicode.Is(unicode.Cf, r) {
			return r, true
		}
	}
	return 0, false
}
