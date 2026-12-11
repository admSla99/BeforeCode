// Command bfc-desktop is the BeforeCode Desktop app: it reviews plans by
// running bfc with --json (ADR 0026).
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
	"github.com/admSla99/BeforeCode/desktop/internal/service"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// The service reports each bfc sync to the window as this event.
	application.RegisterEvent[service.SyncResult]("sync")
}

func main() {
	// A missing bfc is reported in the window, not here.
	runner, _ := bfccli.New()
	settings, err := service.SettingsPath()
	if err != nil {
		log.Fatal(err)
	}
	var app *application.App
	choose := func() (string, error) {
		return app.Dialog.OpenFile().
			SetTitle("Open a repository").
			CanChooseDirectories(true).
			CanChooseFiles(false).
			PromptForSingleSelection()
	}
	svc := service.New(runner, settings, choose)
	app = application.New(application.Options{
		Name:        "BeforeCode",
		Description: "Review BeforeCode plans",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	service.SetSyncEmitter(svc, func(r service.SyncResult) { app.Event.Emit("sync", r) })
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "BeforeCode",
		Width:  1100,
		Height: 720,
		URL:    "/",
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
