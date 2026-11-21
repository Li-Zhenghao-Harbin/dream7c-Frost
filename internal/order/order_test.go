package order

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeyNormalizesCaseAndSeparators(t *testing.T) {
	dir := t.TempDir()
	want := strings.ToLower(filepath.ToSlash(filepath.Clean(dir)))
	if got := filepath.ToSlash(Key(dir)); got != want {
		t.Fatalf("Key(%q) = %q", dir, got)
	}
	if Key("   ") != "" {
		t.Fatal("空目录应返回空键")
	}
}

func TestSetWritesCleanList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.json")
	s := &Store{path: path, data: map[string][]string{}}
	dir := filepath.Join(t.TempDir(), "数据")

	if err := s.Set(dir, []string{"乙", " 甲 ", "甲", ""}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stored := map[string][]string{}
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}
	got := stored[Key(dir)]
	if len(got) != 2 || got[0] != "乙" || got[1] != "甲" {
		t.Fatalf("落盘顺序 = %v", got)
	}

	// 空列表等于清掉这个目录的自定义顺序。
	if err := s.Set(dir, nil); err != nil {
		t.Fatal(err)
	}
	snap := s.Snapshot()
	if _, exists := snap[Key(dir)]; exists {
		t.Fatalf("清空后不应保留: %v", snap)
	}
}

func TestLoadReadsWrittenOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.json")
	dir := filepath.Join(t.TempDir(), "数据")
	s := &Store{path: path, data: map[string][]string{}}
	if err := s.Set(dir, []string{"丙", "甲", "乙"}); err != nil {
		t.Fatal(err)
	}

	reloaded := load(path)
	got := reloaded.Snapshot()[Key(dir)]
	if len(got) != 3 || got[0] != "丙" || got[1] != "甲" || got[2] != "乙" {
		t.Fatalf("重新读取的顺序 = %v", got)
	}

	// 文件损坏时当作空表，不 panic。
	if err := os.WriteFile(path, []byte("{坏掉"), 0o644); err != nil {
		t.Fatal(err)
	}
	if len(load(path).Snapshot()) != 0 {
		t.Fatal("损坏文件应回落到空表")
	}
}

func TestSnapshotIsCopy(t *testing.T) {
	s := &Store{path: filepath.Join(t.TempDir(), "order.json"), data: map[string][]string{"c:\\a": {"x"}}}
	got := s.Snapshot()
	got["c:\\a"][0] = "改掉"
	if s.data["c:\\a"][0] != "x" {
		t.Fatal("Snapshot 应返回拷贝")
	}
}
