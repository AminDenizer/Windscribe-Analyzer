package main

import (
	"embed"
	"log"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// AppVersion is injected at build time via -ldflags "-X main.AppVersion=...".
var AppVersion = "dev"

func main() {
	// Create an instance of the app structure
	app := NewApp()
	paths, err := resolveStorage()
	if err != nil {
		log.Fatal(err)
	}
	if err := paths.prepare(); err != nil {
		log.Fatal(err)
	}
	db, err := NewDatabaseManager(filepath.Join(paths.Data, "windscribe_results.db"))
	if err != nil {
		log.Fatalf("database initialization: %v", err)
	}
	app.paths, app.db = paths, db
	defer db.db.Close()

	// Create application with options
	title := "Windscribe Analyzer"
	if AppVersion != "" && AppVersion != "dev" {
		title = "Windscribe Analyzer " + AppVersion
	}
	err = wails.Run(&options.App{
		Title:     title,
		Width:     1200,
		Height:    800,
		MinWidth:  980,
		MinHeight: 680,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
