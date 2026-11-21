//go:build !windows

package main

// 非 Windows 平台没有 GDI 枚举，先用一份静态名单兜底（本项目主要面向 Windows）。
func fontChoices() []string {
	return []string{
		"Microsoft YaHei UI", "微软雅黑", "宋体", "等线", "楷体", "仿宋", "黑体",
		"Segoe UI", "Georgia", "Times New Roman", "Consolas", "Arial",
	}
}
