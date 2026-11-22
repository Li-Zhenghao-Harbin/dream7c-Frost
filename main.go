package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := &App{}

	err := wails.Run(&options.App{
		Title:     "柒幻 霜降",
		Width:     1360,
		Height:    880,
		MinWidth:  1080,
		MinHeight: 680,
		// 启动先隐藏，domReady 里最大化后再显示，避免先闪一个小窗。
		StartHidden:      true,
		WindowStartState: options.Maximised,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// 与前端 --fr-bg 同色，窗口缩放时边缘不露白。
		BackgroundColour: &options.RGBA{R: 250, G: 250, B: 253, A: 1},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatalf("柒幻 霜降启动失败: %v", err)
	}
}
