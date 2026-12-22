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
		if d.cursor == len(d.frames)-2 && len(d.v.History) != 5 {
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
	for _, n := range []string{"44", "46", "46"} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"auth":{"token":"test"},"map":{"matchid":"12","name":"dota","clock_time":`+n+`,"paused":false,"game_state":"DOTA_GAMERULES_STATE_GAME_IN_PROGRESS"},"player":{"team_name":"radiant","activity":"playing"}}`))
		srv.Handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	if v.Revision != 2 || len(v.History) != 1 || v.History[0].Trigger != 45 {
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
