package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/the1812/Touhou-Tagger/go/gui/internal/bridge"
	"github.com/the1812/Touhou-Tagger/go/internal/bootstrap"
	"github.com/the1812/Touhou-Tagger/go/internal/config"
	"github.com/the1812/Touhou-Tagger/go/internal/imagecodec"
	wails "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/embed
var embeddedAssets embed.FS

func main() {
	assets, err := fs.Sub(embeddedAssets, "frontend/embed/dist")
	if err != nil {
		log.Fatalf("load frontend assets: %v", err)
	}
	storedConfig, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}
	codec, err := imagecodec.New(context.Background(), imagecodec.Options{})
	if err != nil {
		log.Fatalf("initialize image pipeline: %v", err)
	}
	baseService, err := bootstrap.NewService(bootstrap.Options{CoverProcessor: codec})
	if err != nil {
		log.Fatalf("initialize metadata services: %v", err)
	}
	backend := bridge.NewBackend(bridge.BackendOptions{
		Context: context.Background(),
		Config:  storedConfig,
		Service: baseService,
	})
	staticAssets := wails.AssetFileServerFS(assets)
	savedWindowState, err := loadWindowState()
	if err != nil {
		log.Printf("load GUI state: %v", err)
	}

	app := wails.New(wails.Options{
		Name:        "Touhou Tagger",
		Description: "Touhou Tagger",
		Assets: wails.AssetOptions{
			Handler: backend.AssetHandler(staticAssets),
		},
	})

	window := app.Window.NewWithOptions(wails.WebviewWindowOptions{
		Title:            "Touhou Tagger",
		EnableFileDrop:   true,
		Width:            savedWindowState.Width,
		Height:           savedWindowState.Height,
		MinWidth:         minimumWindowWidth,
		MinHeight:        minimumWindowHeight,
		BackgroundColour: wails.NewRGB(248, 245, 241),
		URL:              "/",
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *wails.WindowEvent) {
		files := event.Context().DroppedFiles()
		if len(files) == 0 {
			return
		}
		for _, file := range files {
			info, err := os.Stat(file)
			if err != nil || !info.IsDir() {
				return
			}
		}
		app.Event.Emit("gui:directories-dropped", files)
	})
	if savedWindowState.Maximised {
		window.Maximise()
	}
	windowState := newWindowStateTracker(savedWindowState, window)
	backend.Attach(app, window)
	serviceOptions := wails.ServiceOptions{MarshalError: bridge.MarshalError}
	app.RegisterService(wails.NewServiceWithOptions(backend.Workspace, serviceOptions))
	app.RegisterService(wails.NewServiceWithOptions(backend.Batch, serviceOptions))
	app.RegisterService(wails.NewServiceWithOptions(backend.Settings, serviceOptions))
	app.RegisterService(wails.NewServiceWithOptions(backend.Appearance, serviceOptions))
	app.RegisterService(wails.NewServiceWithOptions(backend.Dump, serviceOptions))
	app.OnShutdown(func() {
		backend.Close()
		if err := windowState.save(window); err != nil {
			log.Printf("save GUI state: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := codec.Close(ctx); err != nil {
			log.Printf("close image pipeline: %v", err)
		}
	})

	if err := app.Run(); err != nil {
		log.Fatalf("run application: %v", err)
	}
}
