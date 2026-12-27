package reminder

import (
	"encoding/json"
	"reflect"
	"testing"
	"timer/internal/match"
)

func active(n int) match.State {
	return match.State{Session: 1, Connection: match.Connected, Mode: "玩家", Phase: match.Active, Clock: &n}
}
func TestSchedule(t *testing.T) {
	e := Engine{Config: withNeutral("")}
	for _, c := range []struct {
		at, count int
		first     string
	}{
		{44, 0, ""}, {46, 1, "neutral.prepare"}, {46, 0, ""}, {44, 0, ""}, {45, 0, ""}, {60, 1, "neutral.execute"}, {89, 0, ""}, {90, 1, "rune.water.prepare"}, {105, 1, "neutral.prepare"}, {120, 1, "neutral.execute"}, {165, 2, "lotus.prepare"}, {330, 1, "rune.power.prepare"}, {345, 2, "lotus.prepare"}, {450, 1, "rune.power.prepare"}, {900, 1, "tormentor.execute"}, {901, 0, ""},
	} {
		due, next := e.Step(active(c.at))
		if len(due) != c.count || len(due) > 0 && due[0].Resource != c.first {
			t.Fatalf("%d: %+v", c.at, due)
		}
		for _, n := range next {
			if n.Trigger <= c.at {
				t.Fatal(n)
			}
		}
	}
}
func TestBoundaries(t *testing.T) {
	for _, change := range []func(*match.State){
		func(s *match.State) { s.Phase = match.Paused }, func(s *match.State) { s.Phase = match.Unknown }, func(s *match.State) { s.Phase = match.End }, func(s *match.State) { s.Connection = match.Stale }, func(s *match.State) { s.Session = 0 }, func(s *match.State) { s.Mode = "观战" }, func(s *match.State) { s.Clock = nil }} {
		e := Engine{Config: withNeutral("")}
		e.Step(active(44))
		s := active(45)
		change(&s)
		for _, state := range []match.State{s, active(46)} {
			if due, _ := e.Step(state); len(due) != 0 {
				t.Fatal(due)
			}
		}
	}
}
func TestEditAndSwitch(t *testing.T) {
	e := Engine{Config: withNeutral("")}
	e.Step(active(44))
	e.Step(active(45))
	e.Replace(withNeutral("core"))
	e.Step(active(40))
	if due, _ := e.Step(active(45)); len(due) != 0 {
		t.Fatal(due)
	}
	c := withNeutral("core")
	c.Rules[0].Before = []int{10}
	e.Replace(c)
	for _, session := range []uint64{1, 2} {
		for _, n := range []int{49, 50} {
			s := active(n)
			s.Session = session
			due, _ := e.Step(s)
			if len(due) != n-49 {
				t.Fatal(due)
			}
		}
	}
}
func TestExpiration(t *testing.T) {
	c := withNeutral("")
	c.Rules = c.Rules[:1]
	r := &c.Rules[0]
	r.Late = 5
	r.Before = []int{1, 0}
	end := 60
	r.Until = &end
	e := Engine{Config: c}
	e.Step(active(58))
	due, next := e.Step(active(60))
	if len(due) != 1 || due[0].Lead != 0 || due[0].Valid(66) || len(next) != 0 {
		t.Fatal(due, next)
	}
	e = Engine{Config: c}
	e.Step(active(58))
	if due, _ = e.Step(active(66)); len(due) != 0 {
		t.Fatal(due)
	}
}
func TestValidation(t *testing.T) {
	for _, edit := range []func(*Config){
		func(c *Config) { c.Rules[0].Interval = 0 }, func(c *Config) { c.Rules[0].Before = []int{-1} }, func(c *Config) { c.Rules[0].ID = c.Rules[1].ID }, func(c *Config) { c.Version = "old" }} {
		c := Preset("")
		edit(&c)
		b, _ := json.Marshal(c)
		if _, e := Parse(string(b)); e == nil {
			t.Fatal("accepted invalid rule")
		}
	}
}

func TestUpgradeAndOptionalBounty(t *testing.T) {
	for _, role := range []string{"", "all", "mid", "support", "core"} {
		c := Preset(role)
		for i, r := range c.Rules {
			switch r.ID {
			case "bounty":
				if r.Enabled {
					t.Fatal(role, "bounty enabled")
				}
				c.Rules[i].Enabled = true
				c.Rules[i].Roles = []string{"support"}
			case "rune.water":
				c.Rules[i].Name = "水符"
			case "lotus":
				c.Rules[i].Before = []int{10}
				c.Rules[i].Until = nil
			case "rune.power":
				c.Rules[i].Before = []int{15, 0}
			}
		}
		c.Version = "7.42-dev.1"
		data, _ := json.Marshal(c)
		got, e := Parse(string(data))
		if e != nil || !reflect.DeepEqual(got, Preset(role)) {
			t.Fatal(role, e, got)
		}
	}
	c := Preset("")
	c.Version = "7.42-dev.1"
	for i := range c.Rules {
		c.Rules[i].Before = []int{25}
	}
	data, _ := json.Marshal(c)
	got, e := Parse(string(data))
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range got.Rules {
		if !reflect.DeepEqual(r.Before, []int{25}) {
			t.Fatal(r)
		}
	}
}

func TestLotusCutoff(t *testing.T) {
	e := Engine{Config: Preset("")}
	for _, at := range []int{165, 345, 525, 705} {
		e.Step(active(at - 1))
		due, _ := e.Step(active(at))
		found := false
		for _, ev := range due {
			if ev.ID == "lotus" {
				found = true
			}
		}
		if found != (at < 540) {
			t.Fatal(at, due)
		}
	}
}

func withNeutral(role string) Config {
	c := Preset(role)
	c.Rules[0].Enabled = true
	return c
}

func TestNeutralOptIn(t *testing.T) {
	for _, role := range []string{"", "all", "core", "support", "mid"} {
		c := Preset(role)
		if c.Rules[0].ID != "neutral" || c.Rules[0].Enabled {
			t.Fatal(role)
		}
		c.Version = "7.42-dev.3"
		c.Rules[0].Until = nil
		c.Rules[0].Enabled = true
		raw, _ := json.Marshal(c)
		got, err := Parse(string(raw))
		if err != nil || !reflect.DeepEqual(got, Preset(role)) {
			t.Fatal(role, err, got)
		}
	}
	e := Engine{Config: withNeutral("core")}
	for _, at := range []int{465, 480, 525, 540} {
		e.Step(active(at - 1))
		due, _ := e.Step(active(at))
		found := false
		for _, ev := range due {
			if ev.ID == "neutral" {
				found = true
			}
		}
		if found != (at <= 480) {
			t.Fatal(at, due)
		}
	}
}

func TestRuneSchedule(t *testing.T) {
	e := Engine{Config: Preset("")}
	for _, at := range []int{90, 210, 330, 450, 592, 712, 832, 1192} {
		e.Step(active(at - 1))
		due, _ := e.Step(active(at))
		lead := 30
		if at >= 592 {
			lead = 8
		}
		if len(due) != 1 || due[0].Lead != lead || due[0].Target != at+lead {
			t.Fatal(at, due)
		}
	}
	for _, at := range []int{570, 690, 810} {
		e.Step(active(at - 1))
		due, _ := e.Step(active(at))
		for _, ev := range due {
			if ev.Resource == "rune.power.prepare" {
				t.Fatal(ev)
			}
		}
	}
}

func TestUpgradeRuneTimings(t *testing.T) {
	c := Preset("")
	c.Version = "7.42-dev.4"
	c.Rules = c.Rules[1:3]
	c.Rules[0].Before = []int{20}
	c.Rules[1].Until = nil
	c.Rules[1].Enabled = false
	c.Rules[1].Channels = []string{"overlay"}
	data, _ := json.Marshal(c)
	got, err := Parse(string(data))
	if err != nil || len(got.Rules) != 3 || got.Rules[0].Before[0] != 30 || *got.Rules[1].Until != 480 || got.Rules[2].Enabled || got.Rules[2].Before[0] != 8 || !reflect.DeepEqual(got.Rules[2].Channels, []string{"overlay"}) {
		t.Fatal(err, got)
	}
}

func TestCountdownBeyondAudioPreview(t *testing.T) {
	c := Preset("")
	c.Rules = c.Rules[:2]
	c.Rules[0].Enabled = true
	c.Rules[0].Channels = []string{"audio"}
	c.Rules[0].Interval = 3
	e := Engine{Config: c}
	_, next := e.Step(active(44))
	if len(next) != 5 || next[4].Trigger >= 90 || e.NextOverlay == nil || e.NextOverlay.Trigger != 90 {
		t.Fatal(next, e.NextOverlay)
	}
	e.Break()
	if e.NextOverlay != nil {
		t.Fatal("stale countdown")
	}
}
