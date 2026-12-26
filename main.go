package main

import (
	"embed"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"log/slog"
	"os"
	"path/filepath"
	"runtime"
)

const version = "0.1.14-dev"

//go:generate go run ./tools/appicon
//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --in tools/appicon/winres.json --arch amd64

//go:embed frontend/public/timer.png
var icon []byte

//go:embed all:frontend/dist
var assets embed.FS

var bundledVoice map[string]string

func audioEnabled(demo, bundled, external bool) bool {
	return !demo && (bundled || external)
}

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
	if path := os.Getenv("DOTA_TIMER_VOICE_DIR"); audioEnabled(d.v.Demo, len(bundledVoice) > 0, filepath.IsAbs(path)) {
		d.enableAudio(path)
	}
	app := application.New(application.Options{
		Icon:           icon,
		Services:       []application.Service{application.NewService(d)},
		Name:           "Dota Timer",
		Assets:         application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "io.dotatimer.desktop", OnSecondInstanceLaunch: func(application.SecondInstanceData) { go show() }},
		OnShutdown:     func() { d.close(); slog.Info("shutdown") }})
	if runtime.GOOS == "windows" && !d.v.Demo {
		enabled, err := app.Autostart.IsEnabled()
		d.v.StartupAvailable = err == nil
		d.v.Autostart = enabled
		d.setStartup = func(enable bool) error {
			if enable {
				return app.Autostart.Enable()
			}
			return app.Autostart.Disable()
		}
	}
	w = app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Dota Timer · " + version, Width: 1060, Height: 800, MinWidth: 720, MinHeight: 600, URL: "/"})
	close(ready)
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		if d.Snapshot().Prefs.QuitOnClose {
			go app.Quit()
		} else {
			w.Hide()
		}
	})
	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetDarkModeIcon(icon)
	menu := app.NewMenu()
	menu.Add("打开 Dota Timer").OnClick(func(*application.Context) { show() })
	menu.Add("退出").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnDoubleClick(show)
	slog.Info("startup", "version", version)
	d.emit = func(v View) { app.Event.Emit("snapshot", v) }
	d.openFolder = func() error { return app.Env.OpenFileManager(dir, false) }
	setupOverlay(app, d)
	d.begin()
	must(app.Run())
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
