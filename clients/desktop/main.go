package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "anysub",
		Description: "anysub desktop client",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "anysub",
		URL:       "/",
		Width:     1100,
		Height:    760,
		MinWidth:  640,
		MinHeight: 480,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
