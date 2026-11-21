package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultWorkspaceUsesExistingParent(t *testing.T) {
	path, err := DefaultWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != workspaceName {
		t.Fatalf("目录名应为 %q，实际 %q", workspaceName, filepath.Base(path))
	}
	parent := filepath.Dir(path)
	info, err := os.Stat(parent)
	if err != nil || !info.IsDir() {
		t.Fatalf("父目录不存在: %s", parent)
	}
}

func TestConfigDirIsCreated(t *testing.T) {
	dir, err := ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != appDirName {
		t.Fatalf("配置目录名应为 %q，实际 %q", appDirName, filepath.Base(dir))
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("配置目录未创建: %s", dir)
	}
}
