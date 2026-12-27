package main

import (
	"testing"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/reminder"
)

func TestOverlayLifecycle(t *testing.T) {
	now := 10
	s := match.State{Clock: &now, Connection: match.Connected, Phase: match.Active, Mode: "玩家", Session: 1}
	e := reminder.Event{Key: reminder.Key{Session: 1}, Channels: []string{"overlay"}, Trigger: 10, Expires: 12}
	audio := e
	audio.Channels = []string{"audio"}
	high := e
	high.Priority = 90
	var o Overlay
	o.update(s, []reminder.Event{audio, e, high})
	if len(o.Current) != 2 || o.Current[0].Priority != 90 {
		t.Fatal(o)
	}
	now = 14
	o.update(s, nil)
	if len(o.Current) != 2 {
		t.Fatal("early expiry")
	}
	now++
	o.update(s, nil)
	if len(o.Current) != 0 {
		t.Fatal("late expiry")
	}
	now = 10
	o.update(s, []reminder.Event{e})
	s.Phase = match.Paused
	o.update(s, nil)
	if len(o.Current) != 0 {
		t.Fatal("pause")
	}
	s.Phase = match.Active
	o.update(s, []reminder.Event{e})
	s.Session++
	o.update(s, nil)
	if len(o.Current) != 0 {
		t.Fatal("session leak")
	}
}
func TestOverlayPosition(t *testing.T) {
	x, y := overlayXY(-1920, 20, 1920, 1080, 0, overlayWidth, overlayHeight)
	if x != -overlayWidth-24 || y != 44 {
		t.Fatal(x, y)
	}
	x, y = overlayXY(0, 0, 120, 80, 2, overlayWidth, 130)
	if x != 0 || y != 0 {
		t.Fatal(x, y)
	}
}

func TestOverlayPreview(t *testing.T) {
	d := Desktop{emit: func(View) {}}
	d.loadPreferences()
	d.v.Demo = true
	d.v.Match.Connection = match.Waiting
	d.v.Overlay.Available = true
	if err := d.Action("overlay-preview", ""); err != nil || !d.v.Overlay.Preview {
		t.Fatal(err)
	}
	d.v.Match.Connection = match.Connected
	d.v.Match.Phase = match.Paused
	d.v.Overlay.update(d.v.Match, nil)
	if !d.v.Overlay.Preview {
		t.Fatal("manual preview interrupted")
	}
	if err := d.Action("overlay-preview", ""); err != nil || d.v.Overlay.Preview {
		t.Fatal("stop preview while paused")
	}
	if err := d.Action("overlay-preview", ""); err != nil || !d.v.Overlay.Preview {
		t.Fatal("start preview while paused")
	}
	if err := d.Action("overlay", ""); err != nil || !d.v.Overlay.Hidden {
		t.Fatal(err)
	}
}

func TestOverlayFit(t *testing.T) {
	for _, tc := range []struct{ rows, scale, w, h int }{
		{0, 100, 220, 70}, {1, 100, 220, 70}, {2, 100, 220, 100}, {3, 100, 220, 130}, {1, 70, 154, 49}, {2, 85, 187, 85},
	} {
		w, h := overlaySize(tc.rows, tc.scale)
		if w != tc.w || h != tc.h {
			t.Fatal(tc, w, h)
		}
	}
	for i, want := range []int{2, 0, 1, 3} {
		if got := screenIndex(i, 2); got != want {
			t.Fatal(i, got)
		}
	}
}

func TestDragWithinWorkArea(t *testing.T) {
	for _, tc := range []struct{ x, y, left, top, wantX, wantY int }{
		{400, 350, 0, 0, 370, 330},
		{-1700, 350, -1920, 0, -1730, 330},
		{-1919, 2, -1920, 0, -1920, 0},
		{1919, 1079, 0, 0, 1700, 1010},
	} {
		x, y := dragPosition(tc.x, tc.y, 30, 20, tc.left, tc.top, 1920, 1080, 220, 70)
		if x != tc.wantX || y != tc.wantY {
			t.Fatal(tc, x, y)
		}
	}
}

func TestExpandedOverlayDrag(t *testing.T) {
	d := Desktop{}
	d.v.Prefs.Size = 100
	d.v.Overlay.Current = make([]reminder.Event, 3)
	calls := 0
	d.dragOverlay = func(dx, dy, w, h int) {
		calls++
		if w != 220 || h != 130 {
			t.Fatal(w, h)
		}
	}
	d.DragOverlay(219, 129)
	d.DragOverlay(221, 129)
	d.DragOverlay(219, 131)
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestEnableLiveOverlayDuringPreview(t *testing.T) {
	d := Desktop{emit: func(View) {}}
	d.loadPreferences()
	d.v.Overlay.Available = true
	for _, op := range []string{"overlay", "overlay-preview", "overlay"} {
		if err := d.Action(op, ""); err != nil {
			t.Fatal(err)
		}
	}
	if d.v.Prefs.Hidden || d.v.Overlay.Hidden || d.v.Overlay.Preview {
		t.Fatal(d.v.Overlay)
	}
}

func TestLiveCountdown(t *testing.T) {
	d := Desktop{emit: func(View) {}}
	d.loadPreferences()
	d.v.Overlay.Available = true
	d.applyRules(reminder.Preset(""))
	p, err := gsi.Decode([]byte(`{"map":{"name":"dota","clock_time":1762,"paused":false,"game_state":"DOTA_GAMERULES_STATE_GAME_IN_PROGRESS"},"player":{"team_name":"dire","activity":"playing"}}`), "")
	if err != nil {
		t.Fatal(err)
	}
	for i, at := range []int{1762, 1791, 1792, 1793, 1797} {
		p.Map.Clock = new(at)
		d.advance(time.Duration(i)*time.Second, &p)
		v := d.Snapshot()
		target := 1800
		if at == 1797 {
			target = 1920
		}
		if len(v.Overlay.Current) != 1 || v.Overlay.Current[0].Target != target {
			t.Fatal(at, v.Overlay)
		}
		if at < 1792 && len(v.History) != 0 {
			t.Fatal("early trigger")
		}
		if at == 1762 {
			for _, want := range []int{0, 1} {
				if err := d.Action("cues-only", ""); err != nil || len(d.Snapshot().Overlay.Current) != want {
					t.Fatal(err, want)
				}
			}
			for _, hidden := range []bool{true, false} {
				if err := d.Action("overlay", ""); err != nil || d.Snapshot().Overlay.Hidden != hidden {
					t.Fatal(err)
				}
			}
		}
	}
	p.Map.Paused = new(true)
	d.advance(6*time.Second, &p)
	if len(d.Snapshot().Overlay.Current) != 0 {
		t.Fatal("paused")
	}
}
