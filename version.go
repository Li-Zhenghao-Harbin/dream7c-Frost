package main

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed wails.json
var wailsJSON []byte

// productVersion 版本号取自 wails.json 的 info.productVersion，与 exe 属性页同源。
//
// 必须 embed：wails.json 是构建期配置，exe 拷到别的目录单独运行时旁边不会有它。
// 解析失败返回空串而不是假默认值——界面显示「—」反而更容易暴露配置丢失。
var productVersion = sync.OnceValue(func() string {
	var cfg struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	if err := json.Unmarshal(wailsJSON, &cfg); err != nil {
		return ""
	}
	return strings.TrimSpace(cfg.Info.ProductVersion)
})
