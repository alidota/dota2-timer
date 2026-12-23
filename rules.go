package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"time"
	"timer/internal/gsi"
	"timer/internal/match"
	"timer/internal/reminder"
	"timer/internal/replay"
)

//go:embed testdata/match.replay
var example []byte

type frame struct {
	at time.Duration
	p  *gsi.Packet
}

func (d *Desktop) load() {
	c := reminder.Preset("")
	b, e := os.ReadFile(filepath.Join(d.dir, "rules.json"))
	if e == nil {
		var stored reminder.Config
		stored, e = reminder.Parse(string(b))
		if e == nil {
			c = stored
		}
	}
	if e != nil && !os.IsNotExist(e) {
		d.v.Message = "规则读取失败，使用内置版本"
	}
	d.applyRules(c)
}
func (d *Desktop) Rules(role string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	c := d.engine.Config
	switch role {
	case "current":
	case "", "all", "support", "mid", "core":
		c = reminder.Preset(role)
	default:
		return "", errors.New("未知预设")
	}
	b, e := json.MarshalIndent(c, "", "  ")
	return string(b), e
}
func (d *Desktop) Save(raw string) error {
	c, e := reminder.Parse(raw)
	if e != nil {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	r, e := os.OpenRoot(d.dir)
	if e != nil {
		return e
	}
	defer r.Close()
	if e = gsi.Replace(r, "rules.json", []byte(raw)); e != nil {
		return e
	}
	d.applyRules(c)
	_, d.v.Next = d.engine.Step(d.v.Match)
	d.v.Overlay.update(d.v.Match, nil, d.engine.OverlayNext)
	d.v.Message = "规则已保存，从当前时刻生效"
	d.publish()
	return nil
}
func (d *Desktop) demo() {
	d.v.Listener = "回放模式，不监听"
	d.v.Setup = "离线"
	must(replay.Run(bytes.NewReader(example), 0, func(at time.Duration, p *gsi.Packet) { d.frames = append(d.frames, frame{at, p}) }))
}
func (d *Desktop) step() {
	if d.cursor == len(d.frames) {
		d.cursor = 0
		d.engine = reminder.Engine{Config: d.engine.Config}
		d.v.Match = match.State{}
		d.v.Overlay.clear()
		d.v.History = nil
	}
	f := d.frames[d.cursor]
	d.cursor++
	d.advance(f.at, f.p)
}

// Match the complete saved config, including lead times and custom rules.
// Derive the label on load/save only, never on a game clock update.
func (d *Desktop) applyRules(c reminder.Config) {
	d.audio.Stop()
	d.v.Overlay.clear()
	d.engine.Replace(c)
	d.v.Version = c.Version
	d.v.Preset = "custom"
	for _, role := range []string{"", "all", "support", "mid", "core"} {
		if reflect.DeepEqual(c, reminder.Preset(role)) {
			d.v.Preset = role
			break
		}
	}
}
