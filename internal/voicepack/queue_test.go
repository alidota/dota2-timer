package voicepack

import (
	"testing"
	"time"
	"timer/internal/match"
	"timer/internal/reminder"
)

func event(id string, priority, expires int) reminder.Event {
	return reminder.Event{Resource: id, Priority: priority, Channels: []string{"audio"}, Expires: expires}
}
func TestQueue(t *testing.T) {
	var q Queue
	a, b, c := event("a", 1, 2), event("b", 3, 0), event("c", 2, 1)
	overlay := event("overlay", 100, 2)
	overlay.Channels = []string{"overlay"}
	duration := func(reminder.Event) time.Duration { return 2 * time.Second }
	first := q.Step(0, 0, []reminder.Event{a, b, c, overlay}, duration)
	if first.Resource != "b" {
		t.Fatal(first)
	}
	if q.Step(time.Second, 1, nil, duration) != nil {
		t.Fatal("overlap")
	}
	if next := q.Step(2*time.Second, 2, nil, duration); next == nil || next.Resource != "a" || q.Expired != 1 {
		t.Fatal(next, q)
	}
	q.Reset()
	if q.Step(2*time.Second, 2, []reminder.Event{a}, duration) == nil {
		t.Fatal("busy after reset")
	}
}
func TestPreview(t *testing.T) {
	e := event("lotus.prepare", 1, 2)
	if Preview(e) != 0 {
		t.Fatal("wrong lead")
	}
	e.Lead = 15
	if Preview(e) != 3*time.Second {
		t.Fatal("short lotus")
	}
	e.Resource = "rune.power.prepare"
	if Preview(e) <= 0 {
		t.Fatal("missing rune cue")
	}
}

func TestPlaybackInterruptions(t *testing.T) {
	for _, reason := range []string{"pause", "session", "rollback", "stale"} {
		t.Run(reason, func(t *testing.T) {
			clock := 1
			s := match.State{Session: 1, Phase: match.Active, Mode: "玩家", Clock: &clock, Connection: match.Connected}
			stops := 0
			p := Player{Duration: Preview, Output: func(id string) bool {
				if id == "" {
					stops++
				}
				return true
			}}
			e := event("wisdom.execute", 1, 10)
			if p.Update(0, s, []reminder.Event{e, e}) == nil {
				t.Fatal("missing start")
			}
			switch reason {
			case "pause":
				s.Phase = match.Paused
			case "session":
				s.Session++
			case "rollback":
				clock--
			case "stale":
				s.Connection = match.Stale
			}
			p.Update(time.Second, s, nil)
			s.Phase, s.Connection = match.Active, match.Connected
			if p.Update(7*time.Second, s, nil) != nil || stops != 1 || p.Cancelled != 1 {
				t.Fatal(stops, p)
			}
		})
	}
}

func TestOutputFailure(t *testing.T) {
	clock := 0
	s := match.State{Session: 1, Phase: match.Active, Mode: "玩家", Clock: &clock, Connection: match.Connected}
	p := Player{Duration: Preview, Output: func(string) bool { return false }}
	if p.Update(0, s, []reminder.Event{event("wisdom.execute", 1, 2)}) != nil {
		t.Fatal("false success")
	}
	p.Output = func(string) bool { return true }
	if p.Update(time.Second, s, []reminder.Event{event("pull.execute", 1, 2)}) == nil {
		t.Fatal("failed clip still busy")
	}
}

func TestCoincidentRune(t *testing.T) {
	w, r := event("wisdom.prepare", 90, 2), event("rune.power.prepare", 85, 2)
	w.Lead, r.Lead = 30, 30
	var q Queue
	got := q.Step(0, 0, []reminder.Event{r, w}, Preview)
	if got == nil || got.Resource != Combined || q.busyUntil != 12*time.Second || q.CombinedCount != 1 || len(q.pending) != 0 {
		t.Fatal(got, q)
	}
	clip := Join(Beep(), Beep(), 100)
	if len(clip) != 44+2*5760 || len(Adjust(clip, 50)) == 0 {
		t.Fatal("invalid combined audio")
	}
}

func TestNewVoiceResources(t *testing.T) {
	for _, id := range []string{"rune.water", "rune.power", "day", "night"} {
		e := event(id+".execute", 1, 2)
		if Preview(e) != 6*time.Second {
			t.Fatal(id)
		}
		e.Resource = id + ".prepare"
		e.Lead = 20
		if Preview(e) != 6*time.Second {
			t.Fatal(id)
		}
	}
	if Join(Beep(), nil, 100) != nil {
		t.Fatal("invalid second clip")
	}
}

func TestNightWithTormentor(t *testing.T) {
	var q Queue
	got := q.Step(0, 0, []reminder.Event{event("night.execute", 50, 2), event("tormentor.execute", 80, 2)}, Preview)
	if got == nil || got.Resource != "tormentor.with-night" || q.busyUntil != 12*time.Second || len(q.pending) != 0 {
		t.Fatal(got, q)
	}
}
