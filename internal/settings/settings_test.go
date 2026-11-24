package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolate 把 APPDATA / USERPROFILE 指到临时目录，避免测试碰真实用户目录。
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	return dir
}

func TestLoadCreatesFileAndFolder(t *testing.T) {
	root := isolate(t)
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := m.Get()
	if cfg.FontFamily != DefaultFontFamily || cfg.DecimalPlaces != DefaultDecimals {
		t.Fatalf("默认值不对: %+v", cfg)
	}
	if cfg.Theme != DefaultTheme {
		t.Fatalf("默认主题应为明亮: %q", cfg.Theme)
	}
	if cfg.WordWrap || cfg.MatrixWithBrackets {
		t.Fatalf("布尔默认值不对: %+v", cfg)
	}
	if info, err := os.Stat(cfg.FolderPath); err != nil || !info.IsDir() {
		t.Fatalf("工作目录未创建: %s", cfg.FolderPath)
	}

	file := filepath.Join(root, "dream7c Frost", "settings.json")
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("设置文件未创建: %s", file)
	}
}

func TestMissingFolderAsksForReselect(t *testing.T) {
	root := isolate(t)
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(root, "工作")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := m.Get()
	cfg.FolderPath = work
	if _, err := m.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(work); err != nil {
		t.Fatal(err)
	}

	reloaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Fatal("目录不在时不应自动重建")
	}
	if reloaded.Get().FolderPath != work {
		t.Fatalf("设置里的目录应保留原值: %q", reloaded.Get().FolderPath)
	}
	if !strings.Contains(reloaded.Warning(), "重新选择") {
		t.Fatalf("应提示重新选择，warning = %q", reloaded.Warning())
	}

	// 目录丢了也要能改其它设置，否则用户连主题都调不了。
	next := reloaded.Get()
	next.FontSize = 16
	if _, err := reloaded.Save(next); err != nil {
		t.Fatalf("目录缺失时保存其它设置应成功: %v", err)
	}

	next = reloaded.Get()
	next.FolderPath = filepath.Join(root, "没有这个目录")
	if _, err := reloaded.Save(next); err == nil {
		t.Fatal("换到不存在的目录应被拒绝")
	}
}

func TestSanitizeClampsBadValues(t *testing.T) {
	isolate(t)
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	empty := m.Get()
	empty.FolderPath = ""
	if _, err := m.Save(empty); err == nil {
		t.Fatal("空工作目录应被拒绝")
	}

	next := m.Get()
	next.FontSize = 99
	next.DecimalPlaces = 20
	next.TextColor = "red"
	next.Theme = "neon"
	next.GenerateSeparator = "ab"
	next.FolderPath = t.TempDir()
	saved, err := m.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	if saved.FontSize != DefaultFontSize || saved.DecimalPlaces != DefaultDecimals {
		t.Fatalf("越界值未收敛: %+v", saved)
	}
	if saved.TextColor != DefaultTextColor || saved.GenerateSeparator != " " {
		t.Fatalf("颜色/分隔符未收敛: %+v", saved)
	}
	if saved.Theme != DefaultTheme {
		t.Fatalf("非法主题未收敛: %q", saved.Theme)
	}
}

func TestLoadRecoversFromBrokenJSON(t *testing.T) {
	root := isolate(t)
	dir := filepath.Join(root, "dream7c Frost")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if m.Warning() == "" {
		t.Fatal("应记录一条提示")
	}
	if m.Get().FontFamily != DefaultFontFamily {
		t.Fatal("应回落到默认设置")
	}
}

func TestPartialSettingsKeepDefaults(t *testing.T) {
	root := isolate(t)
	dir := filepath.Join(root, "dream7c Frost")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"fontFamily":"宋体","fontSize":14,"decimalPlaces":0}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg := m.Get()
	if cfg.FontFamily != "宋体" || cfg.FontSize != 14 {
		t.Fatalf("显式字段未生效: %+v", cfg)
	}
	if cfg.BackgroundColor != DefaultBgColor {
		t.Fatal("缺失字段应保留默认背景色")
	}
	if cfg.Theme != DefaultTheme {
		t.Fatalf("缺失主题应保留默认值: %q", cfg.Theme)
	}
	if cfg.DecimalPlaces != 0 {
		t.Fatalf("显式 0 应被尊重: %d", cfg.DecimalPlaces)
	}
}

func TestThemeDarkRoundTrip(t *testing.T) {
	root := isolate(t)
	dir := filepath.Join(root, "dream7c Frost")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if m.Get().Theme != ThemeDark {
		t.Fatalf("显式暗黑主题未生效: %q", m.Get().Theme)
	}
}

// 手改过的设置常是正斜杠；不归一化的话前端按前缀折树会一份文件都匹配不上。
func TestFolderPathUsesNativeSeparators(t *testing.T) {
	isolate(t)
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	next := m.Get()
	next.FolderPath = strings.ReplaceAll(next.FolderPath, `\`, `/`)
	if !strings.Contains(next.FolderPath, "/") {
		t.Skip("当前平台没有反斜杠路径")
	}
	saved, err := m.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(saved.FolderPath, "/") {
		t.Fatalf("路径分隔符未归一化: %q", saved.FolderPath)
	}
}
