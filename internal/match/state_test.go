package match

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"timer/internal/gsi"
)

func TestState(t *testing.T) {
	p, e := gsi.Decode([]byte(`{"map":{"game_state":"DOTA_GAMERULES_STATE_PRE_GAME","clock_time":-3,"matchid":"42","name":"dota","paused":false},"player":{"team_name":"dire","activity":"playing"}}`), "")
	if e != nil {
		t.Fatal(e)
	}
	var s State
	s.Update(p, 0)
	if !s.Eligible() || *s.Clock != -3 {
		t.Fatal(s)
	}
	s.Tick(6 * time.Second)
	if s.Eligible() || s.Connection != Stale {
		t.Fatal(s)
	}
	for _, id := range []string{"0", "null", `"bad"`, "-1", "18446744073709551615"} {
		p.Map.ID = json.RawMessage(id)
		s.Update(p, 7*time.Second)
		if !s.Eligible() || s.Session != 1 || s.id != 42 {
			t.Fatal(s)
		}
	}
	p.Map.ID = json.RawMessage("42")
	s.Update(p, 8*time.Second)
	if !s.Eligible() || s.Session != 1 {
		t.Fatal(s)
	}
	p.Map.Paused = nil
	s.Update(p, 9*time.Second)
	if s.Eligible() {
		t.Fatal(s)
	}
	p.Map.Paused = new(bool)
	p.Map.Replay = true
	s.Update(p, 10*time.Second)
	if s.Eligible() {
		t.Fatal(s)
	}
	p.Map.Replay = false
	p.Player.Team2 = json.RawMessage("{}")
	s.Update(p, 11*time.Second)
	if s.Eligible() {
		t.Fatal(s)
	}
}

func TestVisibleClockWithBlockedReminders(t *testing.T) {
	p, e := gsi.Decode([]byte(`{"map":{"name":"dota","game_state":"DOTA_GAMERULES_STATE_GAME_IN_PROGRESS","clock_time":44,"matchid":"0"},"player":{"team_name":"radiant"}}`), "")
	if e != nil {
		t.Fatal(e)
	}
	var s State
	s.Update(p, 0)
	if s.Clock == nil || *s.Clock != 44 || s.Eligible() {
		t.Fatal(s)
	}
	for _, field := range []string{"paused", "activity"} {
		if !strings.Contains(s.Blocked(), field) {
			t.Fatal(s.Blocked())
		}
	}
	p.Map.ID = json.RawMessage("987654321")
	p.Map.Paused = new(bool)
	p.Player.Activity = "playing"
	p.Map.Name = "unknown"
	s.Update(p, time.Second)
	if s.Eligible() || !strings.Contains(s.Blocked(), "map.name") || strings.Contains(s.Blocked(), "987654321") {
		t.Fatal(s.Blocked())
	}
	p.Map.Name = "dota"
	s.Update(p, 2*time.Second)
	if !s.Eligible() || s.Blocked() != "" {
		t.Fatal(s.Blocked())
	}
	s.Tick(8 * time.Second)
	if s.Blocked() == "" {
		t.Fatal("missing interruption reason")
	}
}
