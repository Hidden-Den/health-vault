package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"health-vault/llm"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[ProgressEvent]("vault:progress")
	application.RegisterEvent[llm.ServerStatus]("vault:status")
	application.RegisterEvent[llm.ModelDownloadEvent]("vault:model-download")
	application.RegisterEvent[[]string]("vault:files-dropped")
}

func main() {
	vaultSvc := NewVaultService()

	app := application.New(application.Options{
		Name:        "Health Vault",
		Description: "Offline personal medical archive powered by MedGemma 2",
		Services: []application.Service{
			application.NewService(vaultSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Server: application.ServerOptions{
			Host: "127.0.0.1",
			Port: 9090,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "Health Vault",
		Width:          1180,
		Height:         760,
		MinWidth:       860,
		MinHeight:      580,
		EnableFileDrop: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 44,
			Backdrop:                application.MacBackdropNormal,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) > 0 {
			app.Event.Emit("vault:files-dropped", files)
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
