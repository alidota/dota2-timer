// Package replay stores elapsed milliseconds and a restricted GSI payload per line.
package replay

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"timer/internal/gsi"
)

type Recorder struct {
	Out io.Writer
	ids map[uint64]int
}

func (r *Recorder) Write(at time.Duration, p gsi.Packet) error {
	if r.ids == nil {
		r.ids = map[uint64]int{}
	}
	if p.Map != nil {
		m := *p.Map
		p.Map = &m
		if id := p.ID(); id != 0 {
			if r.ids[id] == 0 {
				r.ids[id] = len(r.ids) + 1
			}
			m.ID = json.RawMessage(strconv.Itoa(r.ids[id]))
		} else {
			m.ID = nil
		}
	}
	if p.Player.Team2 != nil {
		p.Player.Team2 = json.RawMessage("{}")
	}
	if p.Player.Team3 != nil {
		p.Player.Team3 = json.RawMessage("{}")
	}
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(r.Out, "%d %s\n", at.Milliseconds(), b)
	return e
}

// A nil packet advances only the watchdog. Invalid frames never connect.
func Run(in io.Reader, speed float64, step func(time.Duration, *gsi.Packet)) error {
	scan := bufio.NewScanner(in)
	scan.Buffer(nil, 256<<10)
	var last time.Duration
	for scan.Scan() {
		stamp, raw, ok := strings.Cut(scan.Text(), " ")
		ms, e := strconv.ParseInt(stamp, 10, 64)
		if !ok || e != nil || ms < last.Milliseconds() || ms > 604800000 {
			return errors.New("invalid replay timestamp")
		}
		now := time.Duration(ms) * time.Millisecond
		for now-last > time.Second {
			if speed > 0 {
				time.Sleep(time.Duration(float64(time.Second) / speed))
			}
			last += time.Second
			step(last, nil)
		}
		if speed > 0 {
			time.Sleep(time.Duration(float64(now-last) / speed))
		}
		last = now
		p, e := gsi.Decode([]byte(raw), "")
		if e != nil {
			step(now, nil)
		} else {
			step(now, &p)
		}
	}
	return scan.Err()
}
