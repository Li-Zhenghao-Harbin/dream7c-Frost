// Package settings 管理 settings.json：加载、校验、原子保存。
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"frost/internal/model"
	"frost/internal/paths"
	"frost/internal/textio"
)

const (
	ThemeLight        = "light"
	ThemeDark         = "dark"
	DefaultTheme      = ThemeLight
	DefaultFontFamily = "微软雅黑"
	DefaultFontSize   = 13
	DefaultTextColor  = "#0f172a"
	DefaultBgColor    = "#ffffff"
	DefaultDecimals   = 15
)

var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Manager 持有当前设置，所有写入串行化。
type Manager struct {
	mu      sync.Mutex
	path    string
	current model.Settings
	warning string
}

// Defaults 返回一份可用的默认设置；工作目录取「文档\柒幻 霜降」。
func Defaults() model.Settings {
	folder, err := paths.DefaultWorkspace()
	if err != nil {
		folder = ""
	}
	return model.Settings{
		Theme:              DefaultTheme,
		FolderPath:         folder,
		FontFamily:         DefaultFontFamily,
		FontSize:           DefaultFontSize,
		TextColor:          DefaultTextColor,
		BackgroundColor:    DefaultBgColor,
		WordWrap:           false,
		DecimalPlaces:      DefaultDecimals,
		GenerateSeparator:  " ",
		MatrixWithBrackets: false,
	}
}

// Load 读取设置；文件损坏或字段越界时回落默认值并记录一条提示，不阻止启动。
func Load() (*Manager, error) {
	path, err := paths.SettingsFile()
	if err != nil {
		return nil, err
	}

	m := &Manager{path: path, current: Defaults()}
	data, err := os.ReadFile(path)
	firstRun := false
	switch {
	case err == nil:
		var stored storedSettings
		if err := json.Unmarshal(data, &stored); err != nil {
			m.warning = "设置文件无法解析，已使用默认值"
		} else {
			m.current = stored.apply(m.current)
		}
	case os.IsNotExist(err):
		// 首次运行：写一份默认设置，并建出默认工作目录。
		firstRun = true
		if err := m.saveLocked(); err != nil {
			m.warning = "设置文件创建失败：" + err.Error()
		}
	default:
		m.warning = "设置文件读取失败，已使用默认值"
	}

	// 只有首次运行才替用户建目录；之后目录没了就留给文件栏提示重新选择，
	// 不能悄悄建一个空目录把「目录已丢失」盖过去。
	if firstRun {
		if err := m.ensureFolder(); err != nil {
			m.warning = joinWarning(m.warning, err.Error())
		}
	} else if err := m.checkFolder(); err != nil {
		m.warning = joinWarning(m.warning, err.Error())
	}
	if m.warning != "" {
		return m, nil
	}
	return m, nil
}

// Get 返回设置副本。
func (m *Manager) Get() model.Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

// Warning 返回加载期的非致命提示。
func (m *Manager) Warning() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.warning
}

// Save 校验并保存整份设置。
//
// 只有工作目录真的换了才校验它是否存在：目录丢了以后用户仍能改主题、字号，
// 文件栏会自己提示重新选择，不会因为目录不在就整份设置都存不了。
func (m *Manager) Save(next model.Settings) (model.Settings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	next = sanitize(next)
	if strings.TrimSpace(next.FolderPath) == "" {
		return m.current, fmt.Errorf("工作目录不能为空")
	}
	if !samePath(next.FolderPath, m.current.FolderPath) {
		if err := requireFolder(next.FolderPath); err != nil {
			return m.current, err
		}
	}
	m.current = next
	if err := m.saveLocked(); err != nil {
		return m.current, err
	}
	return m.current, nil
}

// SetFolder 只改工作目录（选目录后立即生效）。
func (m *Manager) SetFolder(folder string) (model.Settings, error) {
	next := m.Get()
	next.FolderPath = folder
	return m.Save(next)
}

func (m *Manager) saveLocked() error {
	data, err := json.MarshalIndent(m.current, "", "  ")
	if err != nil {
		return fmt.Errorf("设置序列化失败: %w", err)
	}
	data = append(data, '\n')
	if err := textio.WriteAtomic(m.path, data); err != nil {
		return fmt.Errorf("设置保存失败: %w", err)
	}
	return nil
}

func (m *Manager) ensureFolder() error {
	return m.ensureFolderFor(m.current.FolderPath)
}

// checkFolder 只检查工作目录是否可用，不替用户创建：目录没了由文件栏提示重新选择。
func (m *Manager) checkFolder() error {
	folder := m.current.FolderPath
	if strings.TrimSpace(folder) == "" {
		return fmt.Errorf("工作目录不能为空")
	}
	if !folderExists(folder) {
		return fmt.Errorf("工作目录不存在，请在文件夹面板重新选择：%s", folder)
	}
	return nil
}

func requireFolder(folder string) error {
	if !folderExists(folder) {
		return fmt.Errorf("文件夹不存在: %s", filepath.Base(folder))
	}
	return nil
}

func folderExists(folder string) bool {
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func (m *Manager) ensureFolderFor(folder string) error {
	if strings.TrimSpace(folder) == "" {
		return fmt.Errorf("工作目录不能为空")
	}
	if info, err := os.Stat(folder); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("工作目录不是文件夹: %s", folder)
		}
		return nil
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("无法创建工作目录 %s: %w", filepath.Base(folder), err)
	}
	return nil
}

// storedSettings 用指针区分「字段缺失」与「显式零值」，
// 这样旧版本写下的半份设置不会把布尔默认值覆盖成 false。
type storedSettings struct {
	Theme              *string `json:"theme"`
	FolderPath         *string `json:"folderPath"`
	FontFamily         *string `json:"fontFamily"`
	FontSize           *int    `json:"fontSize"`
	TextColor          *string `json:"textColor"`
	BackgroundColor    *string `json:"backgroundColor"`
	WordWrap           *bool   `json:"wordWrap"`
	DecimalPlaces      *int    `json:"decimalPlaces"`
	GenerateSeparator  *string `json:"generateSeparator"`
	MatrixWithBrackets *bool   `json:"matrixWithBrackets"`
}

func (s storedSettings) apply(base model.Settings) model.Settings {
	if s.Theme != nil {
		base.Theme = *s.Theme
	}
	if s.FolderPath != nil {
		base.FolderPath = *s.FolderPath
	}
	if s.FontFamily != nil {
		base.FontFamily = *s.FontFamily
	}
	if s.FontSize != nil {
		base.FontSize = *s.FontSize
	}
	if s.TextColor != nil {
		base.TextColor = *s.TextColor
	}
	if s.BackgroundColor != nil {
		base.BackgroundColor = *s.BackgroundColor
	}
	if s.WordWrap != nil {
		base.WordWrap = *s.WordWrap
	}
	if s.DecimalPlaces != nil {
		base.DecimalPlaces = *s.DecimalPlaces
	}
	if s.GenerateSeparator != nil {
		base.GenerateSeparator = *s.GenerateSeparator
	}
	if s.MatrixWithBrackets != nil {
		base.MatrixWithBrackets = *s.MatrixWithBrackets
	}
	return sanitize(base)
}

// sanitize 把越界字段拉回合法范围。
func sanitize(s model.Settings) model.Settings {
	if s.Theme != ThemeLight && s.Theme != ThemeDark {
		s.Theme = DefaultTheme
	}
	if s.FontSize < 9 || s.FontSize > 32 {
		s.FontSize = DefaultFontSize
	}
	if s.DecimalPlaces < 0 || s.DecimalPlaces > 15 {
		s.DecimalPlaces = DefaultDecimals
	}
	if s.FontFamily == "" {
		s.FontFamily = DefaultFontFamily
	}
	if !colorPattern.MatchString(s.TextColor) {
		s.TextColor = DefaultTextColor
	}
	if !colorPattern.MatchString(s.BackgroundColor) {
		s.BackgroundColor = DefaultBgColor
	}
	if utf8.RuneCountInString(s.GenerateSeparator) != 1 {
		s.GenerateSeparator = " "
	}
	s.FolderPath = strings.TrimSpace(s.FolderPath)
	// 手改过或用别的方式迁移过来的设置可能是正斜杠；统一成原生分隔符，
	// 否则前端按路径前缀折文件树时会一份都匹配不上，面板显示成空目录。
	if s.FolderPath != "" {
		s.FolderPath = filepath.Clean(s.FolderPath)
	}
	return s
}

func joinWarning(a, b string) string {
	if a == "" {
		return b
	}
	return a + "；" + b
}
