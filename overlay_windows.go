package main

import (
	"log/slog"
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
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			WindowDidMoveDebounceMS:           200,
			// Use DirectComposition for transparent WebView backgrounds.
			ExStyle: w32.WS_EX_NOACTIVATE | w32.WS_EX_NOREDIRECTIONBITMAP | w32.WS_EX_TOOLWINDOW | w32.WS_EX_TOPMOST,
		},
	})
	// Sample once per HUD pointer move, never poll or capture global input.
	d.dragOverlay = func(dx, dy, w, h int) {
		application.InvokeSync(func() {
			x, y, ok := w32.GetCursorPos()
			if !ok {
				return
			}
			point := application.Point{X: x, Y: y}
			screen := application.ScreenNearestPhysicalPoint(point)
			if screen == nil {
				return
			}
			pos := application.PhysicalToDipPoint(point)
			a := screen.WorkArea
			left, top := dragPosition(pos.X, pos.Y, dx, dy, a.X, a.Y, a.Width, a.Height, w, h)
			bounds := application.Rect{X: left, Y: top, Width: w, Height: h}
			if window.Bounds() != bounds {
				window.SetBounds(bounds)
			}
		})
	}
	emit := d.emit
	visible := false
	lastW, lastH := 0, 0
	logWindow := func(event string) {
		s, err := window.GetScreen()
		if err != nil || s == nil {
			slog.Warn("overlay screen unavailable", "event", event)
			return
		}
		w, h := window.Size()
		slog.Info("overlay window", "event", event, "primary", s.IsPrimary, "scale", s.ScaleFactor, "width", w, "height", h)
	}
	window.OnWindowEvent(events.Windows.WindowDidMove, func(*application.WindowEvent) { logWindow("move") })
	window.OnWindowEvent(events.Windows.WindowDPIChanged, func(*application.WindowEvent) { logWindow("dpi") })
	d.emit = func(v View) {
		emit(v)
		show := v.Overlay.Preview || (!v.Overlay.Hidden && len(v.Overlay.Current) > 0 && v.Blocked == "")
		rows := len(v.Overlay.Current)
		if v.Overlay.Preview {
			rows = 1
		}
		w, h := overlaySize(rows, v.Prefs.Size)
		resize := show && (!visible || w != lastW || h != lastH)
		toggle := show != visible
		if resize || toggle {
			if resize {
				lastW, lastH = w, h
			}
			visible = show
			application.InvokeAsync(func() {
				if resize {
					b := window.Bounds()
					b.Width, b.Height = w, h
					if s, err := window.GetScreen(); err == nil && s != nil {
						a := s.WorkArea
						b.X = max(a.X, min(b.X, a.X+a.Width-w))
						b.Y = max(a.Y, min(b.Y, a.Y+a.Height-h))
					}
					window.SetBounds(b)
				}
				if !toggle {
					return
				}
				if show {
					window.Show()
					// A full-screen game can be above another topmost window.
					// Raise the HUD without moving keyboard focus from the game.
					hwnd := w32.HWND(uintptr(window.NativeWindow()))
					raised := w32.SetWindowPos(hwnd, w32.HWND_TOPMOST, 0, 0, 0, 0, w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOACTIVATE)
					slog.Info("overlay shown", "preview", v.Overlay.Preview, "rows", rows, "raised", raised)
					// Resend after WebView2 resumes. Revision guards against stale frames.
					emit(v)
				} else {
					window.Hide()
				}
			})
		}
	}
	var mu sync.Mutex

	place := func(advance, reset bool) {
		mu.Lock()
		defer mu.Unlock()
		screens := app.Screen.GetAll()
		if len(screens) == 0 {
			return
		}
		d.mu.Lock()
		p := d.v.Prefs
		rows := len(d.v.Overlay.Current)
		if d.v.Overlay.Preview {
			rows = 1
		}
		if advance || reset {
			p.Position = (p.Position + 1) % (4 * len(screens))
			if reset {
				p.Position = 0
			}
			if err := d.savePreferences(p); err != nil {
				d.v.Message = "浮窗位置保存失败"
				d.publish()
			}
		}
		d.mu.Unlock()
		slot := p.Position % (4 * len(screens))
		primary := 0
		for i, s := range screens {
			if s.IsPrimary {
				primary = i
				break
			}
		}
		area := screens[screenIndex(slot/4, primary)].WorkArea
		w, h := overlaySize(rows, p.Size)
		x, y := overlayXY(area.X, area.Y, area.Width, area.Height, slot%4, w, h)
		window.SetBounds(application.Rect{X: x, Y: y, Width: w, Height: h})
		logWindow("place")
	}
	d.moveOverlay = func() { place(true, false) }
	d.resetOverlay = func() { place(false, true) }
	var once sync.Once
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		place(false, false)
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
