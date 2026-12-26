package main

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func setupOverlay(app *application.App, d *Desktop) {
	d.v.Overlay.Available = true
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "overlay", Title: "Dota Timer · 浮窗", URL: "/?overlay=1", Width: overlayWidth, Height: overlayHeight,
		Frameless: true, DisableResize: true, AlwaysOnTop: true, Hidden: true,
		BackgroundType: application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
			// Use DirectComposition for transparent WebView backgrounds.
			ExStyle: w32.WS_EX_NOACTIVATE | w32.WS_EX_NOREDIRECTIONBITMAP | w32.WS_EX_TOOLWINDOW | w32.WS_EX_TOPMOST,
		},
	})
	emit := d.emit
	visible := false
	d.emit = func(v View) {
		emit(v)
		show := v.Overlay.Preview || (!v.Overlay.Hidden && len(v.Overlay.Current) > 0 && v.Blocked == "")
		if show != visible {
			visible = show
			application.InvokeAsync(func() {
				if show {
					window.Show()
				} else {
					window.Hide()
				}
			})
		}
	}
	var mu sync.Mutex

	place := func(advance bool) {
		mu.Lock()
		defer mu.Unlock()
		screens := app.Screen.GetAll()
		if len(screens) == 0 {
			return
		}
		d.mu.Lock()
		p := d.v.Prefs
		if advance {
			p.Position = (p.Position + 1) % (4 * len(screens))
			if err := d.savePreferences(p); err != nil {
				d.v.Message = "浮窗位置保存失败"
				d.publish()
			}
		}
		d.mu.Unlock()
		slot := p.Position % (4 * len(screens))
		area := screens[slot/4].WorkArea
		window.SetPosition(overlayXY(area.X, area.Y, area.Width, area.Height, slot%4))
	}
	d.moveOverlay = func() { place(true) }
	var once sync.Once
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		place(false)
		once.Do(func() {
			toggle := app.GlobalShortcut.Register("Ctrl+Alt+O", func() { _ = d.Action("overlay", "") })
			move := app.GlobalShortcut.Register("Ctrl+Alt+P", d.moveOverlay)
			if toggle != nil || move != nil {
				d.mu.Lock()
				d.v.Overlay.ShortcutError = true
				d.publish()
				d.mu.Unlock()
			}
		})
	})
}
