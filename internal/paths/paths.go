// Package paths 统一决定「东西放哪儿」。除这里外，别处不拼用户目录。
package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	appDirName    = "dream7c Frost"
	workspaceName = "柒幻 霜降"
	settingsName  = "settings.json"
	orderName     = "order.json"
	ledgerName    = "ledger.json"
)

// ConfigDir 返回 %APPDATA%\dream7c Frost，不存在则创建。
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法定位配置目录: %w", err)
	}
	dir := filepath.Join(base, appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("无法创建配置目录: %w", err)
	}
	return dir, nil
}

// SettingsFile 返回设置文件完整路径。
func SettingsFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, settingsName), nil
}

// OrderFile 返回文件栏手工顺序的存放路径。
func OrderFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, orderName), nil
}

// LedgerFile 返回分账数据（群组成员与历史记录）的存放路径。
func LedgerFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ledgerName), nil
}

// DefaultWorkspace 返回「文档\柒幻 霜降」。
//
// Windows 的文档目录在中文系统里显示为「文档」但真实路径通常是 Documents，
// 所以按常见位置依次探测；都取不到时退回用户主目录，不能直接用中文目录名猜。
func DefaultWorkspace() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("无法定位用户目录: %w", err)
	}
	candidates := []string{
		filepath.Join(home, "Documents"),
		filepath.Join(home, "文档"),
		filepath.Join(home, "OneDrive", "Documents"),
		filepath.Join(home, "OneDrive", "文档"),
	}
	docs := home
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			docs = candidate
			break
		}
	}
	return filepath.Join(docs, workspaceName), nil
}
