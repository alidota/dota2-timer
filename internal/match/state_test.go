package match

import (
	"encoding/json"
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
		if s.Eligible() || s.Session != 1 {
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
