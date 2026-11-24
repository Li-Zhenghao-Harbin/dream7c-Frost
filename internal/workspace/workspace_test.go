package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeName(t *testing.T) {
	ok := map[string]string{
		"  标题  ": "标题",
		"a.txt":  "a",
		"A.TXT":  "A",
		"x.y":    "x.y",
	}
	for raw, want := range ok {
		got, err := SanitizeName(raw)
		if err != nil || got != want {
			t.Errorf("SanitizeName(%q) = %q, %v", raw, got, err)
		}
	}
	bad := []string{"", "   ", "a/b", "a:b", "con", "nul.txt", "a?b", `a\b`}
	for _, raw := range bad {
		if _, err := SanitizeName(raw); err == nil {
			t.Errorf("SanitizeName(%q) 应当失败", raw)
		}
	}
}

func TestCreateListAndDuplicate(t *testing.T) {
	dir := t.TempDir()
	if _, err := Create(dir, "b", "2 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dir, "a", "3"); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dir, "a", "dup"); err == nil {
		t.Fatal("重名应失败")
	}

	files, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].Name != "a" || files[1].Name != "b" {
		t.Fatalf("排序错误: %+v", files)
	}
	if files[0].Size != 1 {
		t.Fatalf("大小 = %d", files[0].Size)
	}

	doc, err := Duplicate(files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "a - 副本" {
		t.Fatalf("副本名 = %q", doc.Name)
	}
	doc2, err := Duplicate(files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if doc2.Name != "a - 副本 (2)" {
		t.Fatalf("第二份副本名 = %q", doc2.Name)
	}
}

func TestRenameAndDelete(t *testing.T) {
	dir := t.TempDir()
	doc, err := Create(dir, "old", "1 2")
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := Rename(doc.Path, "new")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "new" || filepath.Base(renamed.Path) != "new.txt" {
		t.Fatalf("重命名结果 %+v", renamed)
	}
	if _, err := os.Stat(doc.Path); !os.IsNotExist(err) {
		t.Fatal("旧文件应已消失")
	}
	if err := Delete(renamed.Path); err != nil {
		t.Fatal(err)
	}
	if err := Delete(renamed.Path); err != nil {
		t.Fatalf("重复删除应视为成功: %v", err)
	}
}

func TestListSkipsNonTxt(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.md"), []byte("1"), 0o644)
	os.Mkdir(filepath.Join(dir, "sub.txt"), 0o755)
	files, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "a" {
		t.Fatalf("应只列出 .txt: %+v", files)
	}
	if !strings.HasSuffix(files[0].Path, "a.txt") {
		t.Fatalf("Path 应是完整路径: %q", files[0].Path)
	}
}

func TestListWalksSubdirectories(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "数据", "2026")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	hidden := filepath.Join(dir, ".git")
	if err := os.MkdirAll(hidden, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "根.txt"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(sub, "十月.txt"), []byte("22"), 0o644)
	os.WriteFile(filepath.Join(sub, "note.md"), []byte("4"), 0o644)
	os.WriteFile(filepath.Join(hidden, "hidden.txt"), []byte("3"), 0o644)

	files, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("应只收录可见的 .txt: %+v", files)
	}
	byName := map[string]string{}
	for _, file := range files {
		byName[file.Name] = filepath.Dir(file.Path)
	}
	if byName["根"] != dir {
		t.Fatalf("根目录文件路径不对: %+v", byName)
	}
	if byName["十月"] != sub {
		t.Fatalf("子目录文件路径不对: %+v", byName)
	}
}

func TestResolveFolderFallsBackToRoot(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "数据")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "a.txt")
	os.WriteFile(file, []byte("1"), 0o644)

	if got := ResolveFolder(root, sub); got != sub {
		t.Fatalf("子目录应保留: %q", got)
	}
	for _, bad := range []string{"", filepath.Dir(root), file} {
		if got := ResolveFolder(root, bad); got != filepath.Clean(root) {
			t.Fatalf("ResolveFolder(%q) = %q，应回落到工作目录", bad, got)
		}
	}
}

func TestCreateNumberedAvoidsConflict(t *testing.T) {
	dir := t.TempDir()
	first, err := CreateNumbered(dir, "新建文件", "")
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "新建文件" {
		t.Fatalf("首个文件名 = %q", first.Name)
	}
	second, err := CreateNumbered(dir, "新建文件", "1 2")
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != "新建文件 (2)" || second.Content != "1 2" {
		t.Fatalf("重名新建结果 %+v", second)
	}
	if second.Size != 3 {
		t.Fatalf("大小 = %d", second.Size)
	}
}

func TestFolderReady(t *testing.T) {
	root := t.TempDir()
	if !FolderReady(root) {
		t.Fatal("临时目录应可用")
	}
	if FolderReady("") {
		t.Fatal("空路径不算可用")
	}
	if FolderReady(filepath.Join(root, "没有这个目录")) {
		t.Fatal("缺失目录不算可用")
	}
	file := filepath.Join(root, "a.txt")
	if err := os.WriteFile(file, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if FolderReady(file) {
		t.Fatal("普通文件不算工作目录")
	}
}

func TestResolveFolderCreate(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "数据", "2026")
	got, err := ResolveFolderCreate(root, missing)
	if err != nil {
		t.Fatal(err)
	}
	if got != missing {
		t.Fatalf("缺失子目录应被建出来: %q", got)
	}
	if info, err := os.Stat(missing); err != nil || !info.IsDir() {
		t.Fatalf("目标目录没有创建: %v", err)
	}
	if got, err := ResolveFolderCreate(root, ""); err != nil || got != filepath.Clean(root) {
		t.Fatalf("空目录应收敛到根: %q %v", got, err)
	}
	if got, err := ResolveFolderCreate(root, filepath.Dir(root)); err != nil || got != filepath.Clean(root) {
		t.Fatalf("目录外应收敛到根: %q %v", got, err)
	}

	gone := filepath.Join(t.TempDir(), "已拔掉的盘")
	if _, err := ResolveFolderCreate(gone, ""); err == nil {
		t.Fatal("工作目录不存在时应报错，不能落到当前进程目录")
	}
}

func TestSaveNewCreatesFolderAndNumbers(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "数据", "2026")
	first, err := SaveNew(dir, "临时文件", "1 2 3", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "临时文件" || first.Content != "1 2 3" {
		t.Fatalf("首次保存结果 %+v", first)
	}
	if filepath.Dir(first.Path) != dir {
		t.Fatalf("没有落在指定目录: %q", first.Path)
	}
	second, err := SaveNew(dir, "临时文件", "4 5", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != "临时文件 (2)" {
		t.Fatalf("重名保存应编号: %q", second.Name)
	}
	if _, err := os.Stat(first.Path); err != nil {
		t.Fatalf("首个文件应保留: %v", err)
	}
}

func TestSaveNewKeepsEncoding(t *testing.T) {
	root := t.TempDir()
	doc, err := SaveNew(root, "国标", "一二三", "GB18030")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Encoding != "GB18030" {
		t.Fatalf("编码 = %q", doc.Encoding)
	}
	if doc.Content != "一二三" {
		t.Fatalf("内容 = %q", doc.Content)
	}
}

func TestMoveAcrossFolders(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "数据", "2026")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	doc, err := Create(root, "十月", "1 2 3")
	if err != nil {
		t.Fatal(err)
	}

	moved, err := Move(doc.Path, target)
	if err != nil {
		t.Fatal(err)
	}
	if moved.Name != "十月" || filepath.Dir(moved.Path) != target || moved.Content != "1 2 3" {
		t.Fatalf("移动结果 %+v", moved)
	}
	if _, err := os.Stat(doc.Path); !os.IsNotExist(err) {
		t.Fatal("原文件应已消失")
	}

	// 同名冲突时追加序号，不覆盖已有文件。
	other, err := Create(root, "十月", "7")
	if err != nil {
		t.Fatal(err)
	}
	dup, err := Move(other.Path, target)
	if err != nil {
		t.Fatal(err)
	}
	if dup.Name != "十月 (2)" {
		t.Fatalf("重名移动名 = %q", dup.Name)
	}
}

func TestCreateFolderAndListFolders(t *testing.T) {
	dir := t.TempDir()
	created, err := CreateFolder(dir, "  档案  ")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(created) != "档案" {
		t.Fatalf("文件夹名未去掉首尾空格: %s", created)
	}
	if _, err := CreateFolder(dir, "档案"); err == nil {
		t.Fatal("同名文件夹应失败")
	}
	sub, err := CreateFolder(created, "2026")
	if err != nil {
		t.Fatal(err)
	}

	// 空文件夹也要列出来，前端据此把它画进树里。
	dirs, err := ListFolders(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 2 || !strings.EqualFold(dirs[0], created) || !strings.EqualFold(dirs[1], sub) {
		t.Fatalf("目录列表不对: %v", dirs)
	}

	if _, err := Create(dir, "x", "1"); err != nil {
		t.Fatal(err)
	}
	files, err := List(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("文件列表不对: %v %v", files, err)
	}
}

func TestSanitizeFolderNameKeepsExtension(t *testing.T) {
	if got, err := SanitizeFolderName("a.txt"); err != nil || got != "a.txt" {
		t.Errorf("文件夹名不该剥扩展名: %q %v", got, err)
	}
	if _, err := SanitizeFolderName("a/b"); err == nil {
		t.Error("含路径分隔符应失败")
	}
	if _, err := SanitizeFolderName("  "); err == nil {
		t.Error("空名应失败")
	}
}

func TestRenameAndDeleteFolder(t *testing.T) {
	root := t.TempDir()
	sub, err := CreateFolder(root, "资料")
	if err != nil {
		t.Fatal(err)
	}
	nested, err := CreateFolder(sub, "2026")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Create(nested, "a", "1 2"); err != nil {
		t.Fatal(err)
	}

	renamed, err := RenameFolder(sub, " 档案 ")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(renamed) != "档案" {
		t.Fatalf("重命名结果 = %q", renamed)
	}
	if _, err := os.Stat(filepath.Join(renamed, "2026", "a.txt")); err != nil {
		t.Fatalf("子目录内容应随目录一起改名: %v", err)
	}
	if _, err := os.Stat(sub); !os.IsNotExist(err) {
		t.Fatal("旧目录应不存在")
	}
	if again, err := RenameFolder(renamed, "档案"); err != nil || again != renamed {
		t.Fatalf("同名重命名应原样返回: %q %v", again, err)
	}
	if _, err := CreateFolder(root, "2026"); err != nil {
		t.Fatal(err)
	}
	if _, err := RenameFolder(renamed, "2026"); err == nil {
		t.Fatal("与工作目录里已有的文件夹重名应失败")
	}
	if err := DeleteFolder(renamed); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(renamed); !os.IsNotExist(err) {
		t.Fatal("目录应被删除")
	}
	if err := DeleteFolder(filepath.Join(root, "不存在")); err != nil {
		t.Fatalf("删除不存在的目录应视为成功: %v", err)
	}
}

func TestDuplicateFolder(t *testing.T) {
	root := t.TempDir()
	src, err := CreateFolder(root, "数据")
	if err != nil {
		t.Fatal(err)
	}
	nested, err := CreateFolder(src, "2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "x.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	dup, err := DuplicateFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dup) != "数据 - 副本" {
		t.Fatalf("副本名 = %q", filepath.Base(dup))
	}
	data, err := os.ReadFile(filepath.Join(dup, "2026", "x.txt"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("副本内容 = %q %v", data, err)
	}

	again, err := DuplicateFolder(src)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(again) != "数据 - 副本 (2)" {
		t.Fatalf("第二个副本名 = %q", filepath.Base(again))
	}
}
