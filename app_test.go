package main

import (
	"os"
	"path/filepath"
	"testing"

	"frost/internal/settings"
)

// newTestApp 用临时 APPDATA / USERPROFILE 造一份隔离设置，避免碰到真实配置与文档目录。
func newTestApp(t *testing.T) (*App, string) {
	t.Helper()
	root := t.TempDir()
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "appdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
	t.Setenv("USERPROFILE", root)

	cfg, err := settings.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.SetFolder(work); err != nil {
		t.Fatal(err)
	}
	return &App{cfg: cfg}, work
}

func TestSaveDocumentCreatesMissingFolder(t *testing.T) {
	a, work := newTestApp(t)
	if !a.FolderReady() {
		t.Fatal("工作目录应可用")
	}
	dir := filepath.Join(work, "数据", "2026")
	doc, err := a.SaveDocument(dir, "临时文件", "1 2 3", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "临时文件" || doc.Content != "1 2 3" {
		t.Fatalf("保存结果 %+v", doc)
	}
	if filepath.Dir(doc.Path) != dir {
		t.Fatalf("没有落在指定目录: %q", doc.Path)
	}
	if _, err := os.Stat(doc.Path); err != nil {
		t.Fatalf("文件没有落盘: %v", err)
	}

	second, err := a.SaveDocument(dir, "临时文件", "4 5", "UTF-8")
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != "临时文件 (2)" {
		t.Fatalf("重名应编号: %q", second.Name)
	}
}

func TestSaveDocumentRejectsMissingRoot(t *testing.T) {
	a, work := newTestApp(t)
	if err := os.RemoveAll(work); err != nil {
		t.Fatal(err)
	}
	if a.FolderReady() {
		t.Fatal("目录已删掉，不该报告可用")
	}
	if _, err := a.SaveDocument("", "临时文件", "1", "UTF-8"); err == nil {
		t.Fatal("目录不存在时应报错，不能写到进程当前目录")
	}
	if _, err := a.CreateTextFile(""); err == nil {
		t.Fatal("新建文件也应先要求重新选择目录")
	}
	boot := a.GetBootstrap()
	if boot.FolderReady {
		t.Fatal("Bootstrap 应带上目录不可用标记")
	}
}

func TestWriteFileRecreatesDeletedFolder(t *testing.T) {
	a, work := newTestApp(t)
	dir := filepath.Join(work, "归档")
	created, err := a.CreateTextFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	updated, err := a.WriteFile(created.Path, "9 8 7", created.Encoding)
	if err != nil {
		t.Fatalf("保存到被删掉的目录应直接建回来: %v", err)
	}
	if updated.Content != "9 8 7" {
		t.Fatalf("内容 = %q", updated.Content)
	}
	if _, err := os.Stat(created.Path); err != nil {
		t.Fatalf("文件没有落盘: %v", err)
	}
}
