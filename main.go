package main

import (
	"embed"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/icons"
	"log/slog"
	"os"
	"path/filepath"
)

const version = "0.1.2-dev"

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dir, err := os.UserConfigDir()
	must(err)
	dir = filepath.Join(dir, "DotaTimer")
	must(os.MkdirAll(dir, 0700))
	f, err := os.OpenFile(filepath.Join(dir, "timer.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	must(err)
	defer f.Close()
	slog.SetDefault(slog.New(slog.NewJSONHandler(f, nil)))
	ready := make(chan struct{})
	var w *application.WebviewWindow
	show := func() { <-ready; w.Show(); w.Restore(); w.Focus() }
	d := &Desktop{dir: dir}
	d.v.Demo = len(os.Args) > 1 && os.Args[1] == "--demo"
	app := application.New(application.Options{
		Services:       []application.Service{application.NewService(d)},
		Name:           "Dota Timer",
		Assets:         application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "io.dotatimer.desktop", OnSecondInstanceLaunch: func(application.SecondInstanceData) { go show() }},
		OnShutdown:     func() { d.close(); slog.Info("shutdown") }})
	w = app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Dota Timer · " + version, Width: 960, Height: 760, URL: "/"})
	close(ready)
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { e.Cancel(); w.Hide() })
	tray := app.SystemTray.New()
	tray.SetIcon(icons.SystrayLight)
	menu := app.NewMenu()
	menu.Add("打开 Dota Timer").OnClick(func(*application.Context) { show() })
	menu.Add("退出").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnDoubleClick(show)
	slog.Info("startup", "version", version)
	d.emit = func(v View) { app.Event.Emit("snapshot", v) }
	d.begin()
	must(app.Run())
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
