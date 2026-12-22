package replay

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
)

func TestSanitize(t *testing.T) {
	p, e := gsi.Decode([]byte(`{"auth":{"token":"secret"},"map":{"matchid":"99999"},"player":{"steamid":"secret","team2":{"name":"secret"}}}`), "secret")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	r := Recorder{Out: &out}
	if e = r.Write(0, p); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(out.String(), "secret") || strings.Contains(out.String(), "99999") || p.ID() != 99999 {
		t.Fatal("privacy")
	}
	out.WriteString("7000 {\n")
	var s match.State
	e = Run(&out, 0, func(now time.Duration, p *gsi.Packet) {
		s.Tick(now)
		if p != nil {
			s.Update(*p, now)
		}
	})
	if e != nil || s.Connection != match.Stale {
		t.Fatal(e, s)
	}
}
