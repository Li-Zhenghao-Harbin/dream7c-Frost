// Package order 记住文件栏里手工拖出来的显示顺序。
//
// 只存「目录 → 文件名列表」这一层偏好：目录里新增的文件不在列表里，
// 前端会把它们按名称排在已知项之后，所以顺序文件过期也不会丢文件。
package order

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"frost/internal/paths"
	"frost/internal/textio"
)

// Store 持有顺序表，读写串行化。
type Store struct {
	mu   sync.Mutex
	path string
	data map[string][]string
}

// Load 读取顺序文件；缺失或损坏都当作「没有自定义顺序」，不阻止启动。
func Load() (*Store, error) {
	path, err := paths.OrderFile()
	if err != nil {
		return nil, err
	}
	return load(path), nil
}

// load 从指定路径读，便于测试不走配置目录。
func load(path string) *Store {
	s := &Store{path: path, data: map[string][]string{}}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return s
	}
	raw := map[string][]string{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return s
	}
	for dir, names := range raw {
		key := Key(dir)
		if key == "" {
			continue
		}
		s.data[key] = clean(names)
	}
	return s
}

// Snapshot 返回一份深拷贝，避免调用方改到内部状态。
func (s *Store) Snapshot() map[string][]string {
	if s == nil {
		return map[string][]string{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string][]string, len(s.data))
	for key, names := range s.data {
		out[key] = append([]string(nil), names...)
	}
	return out
}

// Set 覆盖某个目录的顺序；传空列表等于清掉该目录的自定义顺序。
func (s *Store) Set(dir string, names []string) error {
	if s == nil {
		return nil
	}
	key := Key(dir)
	if key == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(names) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = clean(names)
	}
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return textio.WriteAtomic(s.path, append(data, '\n'))
}

// Key 把目录统一成小写绝对路径：Windows 路径大小写不敏感，键必须稳定。
func Key(dir string) string {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return ""
	}
	if abs, err := filepath.Abs(trimmed); err == nil {
		trimmed = abs
	}
	return strings.ToLower(filepath.Clean(trimmed))
}

func clean(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}
