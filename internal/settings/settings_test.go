package settings

import (
	"os"
	"path/filepath"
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
