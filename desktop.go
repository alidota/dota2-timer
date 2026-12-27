package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/reminder"
	"timer/internal/replay"
	"timer/internal/steam"
	"timer/internal/voicepack"
)

type View struct {
	Autostart, StartupAvailable bool
	Prefs                       Preferences
	HasVoice, Paused            bool
	Build                       string
	Overlay                     Overlay
	Running, Launching          bool
	Preset                      string
	Blocked                     string
	Enabled                     int
	Version                     string
	Next, History               []reminder.Event
	Demo                        bool
	Match                       match.State
	Setup                       gsi.SetupStatus
	Install                     steam.Install
	Listener, Message           string
	Recording                   bool
	Revision                    int
}
type Desktop struct {
	openFolder   func() error
	setStartup   func(bool) error
	audition     bool
	moveOverlay  func()
	resetOverlay func()
	dragOverlay  func(int, int, int, int)
	launchUntil  time.Time
	engine       reminder.Engine
	audio        voicepack.Player
	frames       []frame
	cursor       int
	mu           sync.Mutex
	v            View
	dir, token   string
	emit         func(View)
	start        time.Time
	server       *http.Server
	stop         chan struct{}
	wg           sync.WaitGroup
	file         *os.File
	rec          replay.Recorder
	recordStart  time.Duration
}

func (d *Desktop) Snapshot() View { d.mu.Lock(); defer d.mu.Unlock(); return d.view() }
func (d *Desktop) publish()       { d.v.Revision++; d.emit(d.view()) }
func (d *Desktop) view() View {
	v := d.v
	v.Blocked = v.Match.Blocked()
	// A countdown is presentation only. Never enqueue it as a live cue.
	if next := d.engine.NextOverlay; next != nil && v.Blocked == "" && !v.Prefs.CuesOnly && len(v.Overlay.Current) == 0 {
		v.Overlay.Current = []reminder.Event{*next}
	}
	for _, r := range d.engine.Config.Rules {
		if r.Enabled {
			v.Enabled++
		}
	}
	return v
}
func (d *Desktop) begin() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.start = time.Now()
	d.stop = make(chan struct{})
	d.v.Match.Connection = match.Waiting
	d.v.Match.Phase = match.Unknown
	d.load()
	d.loadPreferences()
	if d.v.Demo {
		d.demo()
		return
	}
	var e error
	d.token, e = gsi.Token(d.dir)
	if e != nil {
		d.v.Listener = "令牌文件不可用"
		return
	}
	d.v.Running, _ = steam.Running()
	d.listen(gsi.Address)
	manual, _ := os.ReadFile(filepath.Join(d.dir, "location"))
	d.discover(string(manual))
	if d.v.Install.Game == "" && len(manual) > 0 {
		d.discover("")
	}
	_, e = os.Stat(filepath.Join(d.dir, "disabled"))
	if d.v.Setup == gsi.Missing && errors.Is(e, os.ErrNotExist) && d.server != nil {
		d.configure("install")
	}
	d.wg.Go(func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		process := time.NewTicker(4 * time.Second)
		defer process.Stop()
		for {
			select {
			case <-d.stop:
				return
			case <-process.C:
				running, err := steam.Running()
				d.mu.Lock()
				d.updateLaunch(time.Now(), running, err)
				d.mu.Unlock()
			case <-ticker.C:
				d.mu.Lock()
				d.advance(time.Since(d.start), nil)
				d.mu.Unlock()
			}
		}
	})
}
func (d *Desktop) listen(address string) {
	if d.server != nil || d.token == "" {
		return
	}
	ln, e := net.Listen("tcp4", address)
	if e != nil {
		d.v.Listener = "监听失败，请检查端口占用后重新发现"
		slog.Warn("listen failed")
		return
	}
	srv := gsi.Server(d.token, func(p gsi.Packet) {
		d.mu.Lock()
		defer d.mu.Unlock()
		now := time.Since(d.start)
		if d.file != nil {
			if e := d.rec.Write(now-d.recordStart, p); e != nil {
				d.finish()
				d.v.Message = "录制写入失败"
			}
		}
		d.advance(now, &p)
	})
	d.server = srv
	d.v.Listener = ln.Addr().String()
	d.wg.Go(func() {
		if e := srv.Serve(ln); e != nil && !errors.Is(e, http.ErrServerClosed) {
			d.mu.Lock()
			defer d.mu.Unlock()
			d.server = nil
			d.v.Listener = "监听中断"
			d.publish()
		}
	})
}
func (d *Desktop) advance(now time.Duration, p *gsi.Packet) {
	s := &d.v.Match
	before := *s
	s.Tick(now)
	if s.Connection == match.Stale {
		d.engine.Break()
		d.v.Overlay.clear()
		d.audio.Stop()
	}
	if p != nil {
		s.Update(*p, now)
	}
	if before.Connection != s.Connection {
		slog.Info("connection", "state", s.Connection)
	}
	if before.Clock != nil && s.Clock != nil && *before.Clock == *s.Clock {
		before.Clock = s.Clock
	}
	if before.Connection != s.Connection || before.Clock != s.Clock || before.Phase != s.Phase || before.Mode != s.Mode || before.Session != s.Session || before.Blocked() != s.Blocked() {
		due, next := d.engine.Step(*s)
		if !d.v.Prefs.Muted && !d.v.Paused {
			if played := d.audio.Update(now, *s, due); played != nil {
				d.audition = false // A live cue has replaced the manual sample.
				slog.Info("audio started", "resource", played.Resource, "delay", *s.Clock-played.Trigger)
			}
		}
		if d.v.Overlay.update(*s, due) && !d.v.Prefs.Hidden {
			d.v.Overlay.Preview = false
		}
		d.v.Overlay.Hidden = d.v.Prefs.Hidden && !d.v.Overlay.Preview
		d.v.Next = next
		if before.Session != s.Session {
			d.v.History = nil
		}
		if len(due) > 0 {
			history := append(due, d.v.History...)
			d.v.History = history[:min(len(history), 30)]
			slog.Info("reminders", "count", len(due), "overlayRows", len(d.v.Overlay.Current), "hidden", d.v.Overlay.Hidden, "paused", d.v.Paused, "muted", d.v.Prefs.Muted)
		}
		d.publish()
	}
}
func (d *Desktop) discover(p string) {
	d.v.Install = steam.Find(p)
	if d.v.Install.Game == "" {
		d.v.Setup = "未找到 Dota 2"
		return
	}
	d.configure("check")
}
func (d *Desktop) configure(op string) {
	if d.v.Install.Game == "" || d.token == "" {
		d.v.Message = "请检查游戏目录与本地令牌"
		return
	}
	status, e := gsi.Configure(d.v.Install.Game, d.token, op)
	if e != nil {
		d.v.Setup = gsi.Failed
		d.v.Message = "检查游戏目录权限和专属配置文件"
		return
	}
	d.v.Setup = status
	if op != "check" {
		d.v.Message = "配置已处理，请重新启动游戏"
		slog.Info("configuration", "operation", op)
	}
}
func (d *Desktop) finish() {
	if d.file != nil {
		if e := d.file.Close(); e != nil {
			d.v.Message = "录制关闭失败"
		}
		d.file = nil
		d.v.Recording = false
	}
}
func (d *Desktop) Action(op, path string) error {
	if op == "folder" && d.openFolder != nil {
		return d.openFolder()
	}
	if op == "overlay-live-frame" {
		slog.Info("overlay live frame")
		return nil
	}
	if op == "overlay-drag-press" {
		slog.Info("overlay drag press")
		return nil
	}
	if op == "overlay-primary" && d.resetOverlay != nil {
		d.resetOverlay()
		return nil
	}
	if op == "overlay-move" && d.moveOverlay != nil {
		d.moveOverlay()
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	select {
	case <-d.stop:
		return errors.New("应用正在退出")
	default:
	}
	switch op {
	case "cues-only", "theme", "mute", "tone", "welcome", "volume", "opacity", "size", "quit-on-close":
		return d.preference(op, path)
	case "pause", "resume":
		d.v.Paused = op == "pause"
		if d.v.Paused {
			d.stopAudio()
		}
		d.publish()
		return nil
	case "autostart":
		if !d.v.StartupAvailable || d.setStartup == nil {
			return errors.New("登录启动不可用")
		}
		if err := d.setStartup(!d.v.Autostart); err != nil {
			return err
		}
		d.v.Autostart = !d.v.Autostart
		d.publish()
		return nil
	case "audition":
		return d.auditionClip(path)
	case "stop-audio":
		if d.audition {
			d.stopAudio()
		}
		return nil
	}
	if op == "overlay-preview" && d.v.Overlay.Available {
		d.v.Overlay.Hidden = false
		d.v.Overlay.Preview = !d.v.Overlay.Preview
		if !d.v.Overlay.Preview {
			d.v.Overlay.Hidden = d.v.Prefs.Hidden
		}
		d.publish()
		return nil
	}
	if op == "overlay" && d.v.Overlay.Available {
		d.v.Overlay.Preview = false
		p := d.v.Prefs
		p.Hidden = !p.Hidden
		return d.savePreferences(p)
	}
	d.v.Message = ""
	if d.v.Demo {
		if op != "step" {
			return errors.New("离线回放中")
		}
		d.step()
		return nil
	}
	defer d.publish()
	switch op {
	case "discover":
		d.listen(gsi.Address)
		d.discover(path)
		if d.v.Install.Game == "" {
			return errors.New("未找到游戏，请输入完整安装目录")
		}
		return os.WriteFile(filepath.Join(d.dir, "location"), []byte(path), 0600)
	case "install", "remove":
		if op == "install" && d.server == nil {
			return errors.New("请先解决监听错误，再安装 GSI")
		}
		marker := filepath.Join(d.dir, "disabled")
		if op == "remove" {
			if e := os.WriteFile(marker, nil, 0600); e != nil {
				return e
			}
		} else if e := os.Remove(marker); e != nil && !os.IsNotExist(e) {
			return e
		}
		d.configure(op)
	case "launch":
		if d.server == nil || d.v.Setup != gsi.Ready {
			return errors.New("请先检查监听状态并安装或修复 GSI")
		}
		running, e := steam.Running()
		if e != nil {
			return e
		}
		if running {
			d.v.Running = true
			d.v.Launching = false
			return errors.New("游戏已运行，修改配置后请退出游戏再启动")
		}
		if d.v.Install.Steam == "" {
			return errors.New("未发现 Steam")
		}
		if d.v.Launching {
			return errors.New("正在等待 Dota 2 启动")
		}
		cmd := exec.Command(d.v.Install.Steam, "-applaunch", "570", "-gamestateintegration")
		if e = cmd.Start(); e != nil {
			return e
		}
		d.v.Launching = true
		d.launchUntil = time.Now().Add(45 * time.Second)
		return cmd.Process.Release()
	case "record":
		if d.file != nil {
			d.finish()
			return nil
		}
		f, e := os.OpenFile(filepath.Join(d.dir, time.Now().Format("20060102-150405")+".replay"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		d.file = f
		d.rec = replay.Recorder{Out: f}
		d.recordStart = time.Since(d.start)
		d.v.Recording = true
	default:
		return errors.New("未知操作")
	}
	return nil
}
func (d *Desktop) close() {
	close(d.stop)
	d.mu.Lock()
	srv := d.server
	d.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if e := srv.Shutdown(ctx); e != nil {
			slog.Warn("forcing shutdown")
			srv.Close()
		}
	}
	d.wg.Wait()
	d.mu.Lock()
	d.stopAudio()
	defer d.mu.Unlock()
	d.finish()
}

func (d *Desktop) updateLaunch(now time.Time, running bool, err error) {
	before, pending := d.v.Running, d.v.Launching
	if err == nil {
		d.v.Running = running
	}
	if d.v.Running || !now.Before(d.launchUntil) {
		d.v.Launching = false
	}
	if before != d.v.Running || pending != d.v.Launching {
		d.publish()
	}
}
