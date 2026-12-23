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
	e := Engine{Config: Preset("")}
	for _, c := range []struct {
		at, count int
		first     string
	}{
		{44, 0, ""}, {46, 1, "neutral.prepare"}, {46, 0, ""}, {44, 0, ""}, {45, 0, ""}, {60, 1, "neutral.execute"}, {104, 0, ""}, {105, 2, "rune.water.prepare"}, {120, 2, "rune.water.execute"}, {165, 2, "lotus.prepare"}, {330, 1, "rune.power.prepare"}, {345, 2, "lotus.prepare"}, {450, 1, "rune.power.prepare"}, {900, 2, "tormentor.execute"}, {901, 0, ""},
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
		e := Engine{Config: Preset("")}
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
	e := Engine{Config: Preset("")}
	e.Step(active(44))
	e.Step(active(45))
	e.Replace(Preset("core"))
	e.Step(active(40))
	if due, _ := e.Step(active(45)); len(due) != 0 {
		t.Fatal(due)
	}
	c := Preset("core")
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
	c := Preset("")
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

func TestIndependentOverlayPreview(t *testing.T) {
	e := Engine{Config: Config{Rules: []Rule{
		{ID: "sound", Type: "recurring", Interval: 1, Enabled: true, Before: []int{0}, Channels: []string{"audio"}},
		{ID: "text", Type: "once", Start: 30, Enabled: true, Before: []int{0}, Channels: []string{"overlay"}},
	}}}
	_, next := e.Step(active(0))
	if len(next) != 5 || len(e.OverlayNext) != 1 || e.OverlayNext[0].ID != "text" {
		t.Fatal(next, e.OverlayNext)
	}
	e.Break()
	if len(e.OverlayNext) > 0 {
		t.Fatal("stale preview")
	}
}
