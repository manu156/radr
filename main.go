package main

import (
	"embed"
	"fmt"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Linux SecDashboard",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 1}, // Black Dark Theme base
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		// By default closing the window shuts down Wails unless configured otherwise.
		// Since we cannot run a separate raw GTK-based systray loop safely with Wails on Linux,
		// we disable HideWindowOnClose to allow the user to properly exit the app by closing the window,
		// otherwise they would have no way to open it again or shut down the background trackers cleanly.
		HideWindowOnClose: false,
		Linux: &linux.Options{
			Icon:                icon,
			WindowIsTranslucent: false,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			Appearance:           mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			About: &mac.AboutInfo{
				Title:   "Linux SecDashboard",
				Message: "© 2024",
				Icon:    icon,
			},
		},
	})

	if err != nil {
		fmt.Println("Error:", err.Error())
	}
}
