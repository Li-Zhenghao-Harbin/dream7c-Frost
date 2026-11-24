package textio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoundTripUTF8(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	text := "第一行\nsecond line\n"
	if err := WriteText(path, text, UTF8); err != nil {
		t.Fatal(err)
	}
	got, codec, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != text || codec.Name != UTF8.Name {
		t.Fatalf("round trip = %q (%s)", got, codec.Name)
	}
	raw, _ := os.ReadFile(path)
	if len(raw) >= 3 && raw[0] == 0xEF {
		t.Fatal("UTF-8 不应带 BOM")
	}
}

func TestRoundTripUTF8BOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bom.txt")
	if err := WriteText(path, "带 BOM", UTF8BOM); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !(raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF) {
		t.Fatal("应保留 UTF-8 BOM")
	}
	got, codec, err := Read(path)
	if err != nil || codec.Name != UTF8BOM.Name || got != "带 BOM" {
		t.Fatalf("got %q codec %s err %v", got, codec.Name, err)
	}
}

func TestRoundTripUTF16LE(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "u16.txt")
	if err := WriteText(path, "霜降 ab", UTF16LE); err != nil {
		t.Fatal(err)
	}
	got, codec, err := Read(path)
	if err != nil || codec.Name != UTF16LE.Name || got != "霜降 ab" {
		t.Fatalf("got %q codec %s err %v", got, codec.Name, err)
	}
}

func TestRoundTripGB18030(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gbk.txt")
	text := "中文数据 1 2 3"
	if err := WriteText(path, text, GB18030); err != nil {
		t.Fatal(err)
	}
	got, codec, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != text {
		t.Fatalf("got %q", got)
	}
	if codec.Name != GB18030.Name {
		t.Fatalf("应识别为 GB18030，得到 %s", codec.Name)
	}
	// 保存回去仍然不能漂移成 UTF-8。
	if err := WriteText(path, got, codec); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if len(raw) < 2 || raw[0] == 0xEF || (raw[0] == 0xFF && raw[1] == 0xFE) {
		t.Fatal("GB18030 文件被改成了别的编码")
	}
}

func TestWriteAtomicLeavesNoBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.txt")
	if err := WriteText(path, "v1", UTF8); err != nil {
		t.Fatal(err)
	}
	if err := WriteText(path, "v2", UTF8); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	if string(content) != "v2" {
		t.Fatalf("主文件 = %q", content)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != "data.txt" {
			t.Fatalf("覆盖保存后不应留下额外文件: %s", e.Name())
		}
	}
}

func TestReadRejectsBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "图.png")
	if err := os.WriteFile(path, []byte{0x89, 'P', 'N', 'G', 0x00, 0x10}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Read(path); err == nil || !strings.Contains(err.Error(), "不是文本文件") {
		t.Fatalf("应拒绝二进制文件: %v", err)
	}
	if _, _, err := Read(filepath.Join(dir, "缺失.txt")); err == nil {
		t.Fatal("缺失文件应报错")
	}
	if _, _, err := Read(dir); err == nil {
		t.Fatal("文件夹应报错")
	}
}

func TestReadUTF16NotTakenAsBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "utf16.txt")
	if err := WriteText(path, "一二三", UTF16LE); err != nil {
		t.Fatal(err)
	}
	text, codec, err := Read(path)
	if err != nil || text != "一二三" || codec.Name != UTF16LE.Name {
		t.Fatalf("UTF-16 文件应能正常读取: %q %s %v", text, codec.Name, err)
	}
}

func TestDetectEmptyFile(t *testing.T) {
	text, codec, err := Decode(nil)
	if err != nil || text != "" || codec.Name != UTF8.Name {
		t.Fatalf("空文件应按 UTF-8 处理: %v %s %v", text, codec.Name, err)
	}
}
