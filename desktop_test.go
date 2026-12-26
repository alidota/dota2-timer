package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/reminder"
	"timer/internal/voicepack"
)

func TestDemo(t *testing.T) {
	d := Desktop{dir: t.TempDir(), emit: func(View) {}, v: View{Demo: true}}
	d.begin()
	defer d.close()
	for range d.frames {
		if e := d.Action("step", ""); e != nil {
			t.Fatal(e)
		}
		if d.v.Match.Phase == match.Paused || d.v.Match.Connection == match.Stale {
			if len(d.v.Next) != 0 {
				t.Fatal("stale preview")
			}
		}
		if d.cursor == len(d.frames)-2 && len(d.v.History) != 1 {
			t.Fatal(d.v.History)
		}
	}
	if d.v.Match.Session != 2 || len(d.v.History) != 1 {
		t.Fatal(d.v)
	}
	raw, e := d.Rules("support")
	if e != nil {
		t.Fatal(e)
	}
	if e = d.Save(raw); e != nil {
		t.Fatal(e)
	}
	if d.Save("{}") == nil {
		t.Fatal("bad save")
	}
	d.load()
	if d.engine.Config.Rules[0].Enabled {
		t.Fatal("preset not persisted")
	}
}
func TestHTTPToView(t *testing.T) {
	var v View
	d := Desktop{emit: func(update View) { v = update }, engine: reminder.Engine{Config: reminder.Preset("")}}
	srv := gsi.Server("test", func(p gsi.Packet) { d.advance(time.Second, &p) })
	for _, n := range []string{"99", "100", "100"} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"auth":{"token":"test"},"map":{"matchid":"12","name":"dota","clock_time":`+n+`,"paused":false,"game_state":"DOTA_GAMERULES_STATE_GAME_IN_PROGRESS"},"player":{"team_name":"radiant","activity":"playing"}}`))
		srv.Handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	if v.Revision != 2 || len(v.History) != 1 || v.History[0].Trigger != 100 {
		t.Fatal(v)
	}
}

func TestListenerLifecycle(t *testing.T) {
	d := Desktop{dir: t.TempDir(), emit: func(View) {}}
	d.token = "test"
	d.listen("127.0.0.1:0")
	if d.server == nil {
		t.Fatal("loopback unavailable")
	}
	d.stop = make(chan struct{})
	defer d.close()
	other := Desktop{token: "other"}
	other.listen(d.v.Listener)
	if other.server != nil || !strings.Contains(other.v.Listener, "失败") {
		t.Fatal("port conflict not reported")
	}
	resp, e := (&http.Client{Timeout: 3 * time.Second}).Post("http://"+d.v.Listener+"/", "application/json", strings.NewReader(`{"auth":{"token":"test"}}`))
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || d.Snapshot().Match.Connection != match.Connected {
		t.Fatal("connection")
	}
}

func TestSoloSessions(t *testing.T) {
	d := Desktop{emit: func(View) {}, engine: reminder.Engine{Config: reminder.Preset("")}}
	// Explicit opt-in keeps coverage for an event at the opening horn.
	for i, r := range d.engine.Config.Rules {
		if r.ID == "bounty" || r.ID == "neutral" {
			d.engine.Config.Rules[i].Enabled = true
		}
	}
	p, err := gsi.Decode([]byte(`{"map":{"name":"dota","paused":false},"player":{"team_name":"dire","activity":"playing"}}`), "")
	if err != nil {
		t.Fatal(err)
	}
	step := func(at, clock int, state string, session uint64, count int) {
		t.Helper()
		p.Map.Clock = &clock
		p.Map.State = "DOTA_GAMERULES_STATE_" + state
		d.advance(time.Duration(at)*time.Second, &p)
		v := d.Snapshot()
		if v.Match.Session != session || len(v.History) != count {
			t.Fatalf("frame %d: %+v", at, v)
		}
		if state == "GAME_IN_PROGRESS" && !*p.Map.Paused && (v.Blocked != "" || len(v.Next) == 0) {
			t.Fatalf("frame %d: no preview: %s", at, v.Blocked)
		}
	}
	const live = "GAME_IN_PROGRESS"
	step(0, -1, "PRE_GAME", 1, 0)
	step(1, 0, live, 1, 1)
	p.Map.ID = []byte("0")
	step(2, 44, live, 1, 1)
	p.Map.ID = []byte("42")
	step(3, 46, live, 1, 2)
	p.Map.ID = nil
	*p.Map.Paused = true
	step(4, 46, live, 1, 2)
	*p.Map.Paused = false
	step(5, 46, live, 1, 2)
	d.advance(12*time.Second, nil)
	step(13, 44, live, 1, 2)
	step(14, 46, live, 1, 2)
	step(15, 46, "POST_GAME", 1, 2)
	step(16, 44, live, 2, 0)
	step(17, 45, live, 2, 1)
	step(18, -2, "PRE_GAME", 3, 0)
	step(19, 0, live, 3, 1)
	p.Map.ID = []byte("80")
	step(20, 44, live, 3, 1)
	p.Map.ID = []byte("81")
	step(21, 45, live, 4, 0)
}

func TestSavedPreset(t *testing.T) {
	dir := t.TempDir()
	d := Desktop{dir: dir, emit: func(View) {}}
	for _, role := range []string{"support", "all", "mid", "core", ""} {
		raw, err := d.Rules(role)
		if err != nil {
			t.Fatal(err)
		}
		if err = d.Save(raw); err != nil {
			t.Fatal(err)
		}
		restored := Desktop{dir: dir}
		restored.load()
		if d.Snapshot().Preset != role || restored.Snapshot().Preset != role {
			t.Fatalf("lost %q", role)
		}
	}
	c := reminder.Preset("support")
	c.Rules[0].Before = []int{27}
	d.applyRules(c)
	if d.Snapshot().Preset != "custom" {
		t.Fatal("edited lead incorrectly labeled as preset")
	}
}

func TestGameLaunchState(t *testing.T) {
	now := time.Unix(0, 0)
	d := Desktop{v: View{Launching: true}, launchUntil: now.Add(time.Second), emit: func(View) {}}
	d.updateLaunch(now, false, nil)
	if !d.v.Launching || d.v.Revision != 0 {
		t.Fatal(d.v)
	}
	d.updateLaunch(now, true, nil)
	d.updateLaunch(now, true, nil)
	if d.v.Launching || !d.v.Running || d.v.Revision != 1 {
		t.Fatal(d.v)
	}
	d.updateLaunch(now, false, nil)
	if d.v.Running || d.v.Revision != 2 {
		t.Fatal(d.v)
	}
	d.v.Launching = true
	d.updateLaunch(now.Add(time.Minute), false, nil)
	if d.v.Launching {
		t.Fatal("startup timeout")
	}
}

func TestVoiceControls(t *testing.T) {
	d := Desktop{emit: func(View) {}}
	d.loadPreferences()
	for _, op := range []string{"pause", "mute", "resume"} {
		if err := d.Action(op, ""); err != nil {
			t.Fatal(err)
		}
		if d.v.Paused != (op != "resume") || d.v.Prefs.Muted != (op != "pause") {
			t.Fatal(op)
		}
	}
}

func TestManualPreviewYieldsToReminder(t *testing.T) {
	d := Desktop{emit: func(View) {}, engine: reminder.Engine{Config: reminder.Preset("")}}
	d.v.Overlay.Available = true
	var played []string
	d.audio.Output = func(id string) bool { played = append(played, id); return true }
	d.audio.Duration = voicepack.Preview
	p, err := gsi.Decode([]byte(`{"map":{"name":"dota","clock_time":98,"paused":false,"game_state":"DOTA_GAMERULES_STATE_GAME_IN_PROGRESS"},"player":{"team_name":"dire","activity":"playing"}}`), "")
	if err != nil {
		t.Fatal(err)
	}
	d.advance(0, &p)
	for _, op := range []string{"audition", "overlay-preview"} {
		if err := d.Action(op, "lotus.prepare"); err != nil {
			t.Fatal(err)
		}
	}
	p.Map.Clock = new(99)
	d.advance(time.Second, &p)
	if !d.audition || !d.v.Overlay.Preview {
		t.Fatal("tick interrupted preview")
	}
	p.Map.Clock = new(100)
	d.advance(2*time.Second, &p)
	if d.audition || d.v.Overlay.Preview || len(d.v.Overlay.Current) != 1 {
		t.Fatal("live reminder blocked")
	}
	if err := d.Action("stop-audio", ""); err != nil || len(played) != 2 || played[1] != "rune.water.prepare" {
		t.Fatal(err, played)
	}
}
