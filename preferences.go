package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"timer/internal/gsi"
	"timer/internal/reminder"
	"timer/internal/voicepack"
)

type Preferences struct {
	Theme                                      string
	CuesOnly                                   bool
	Welcomed, Muted, Hidden, Tone, QuitOnClose bool
	Volume, Opacity, Size, Position            int
}

func (p Preferences) valid() bool {
	return (p.Theme == "jade" || p.Theme == "river") && p.Volume >= 0 && p.Volume <= 100 && p.Opacity >= 35 && p.Opacity <= 100 && p.Size >= 70 && p.Size <= 100 && p.Position >= 0 && p.Position < 256
}

func (d *Desktop) loadPreferences() {
	defaults := Preferences{Theme: "jade", Volume: 85, Opacity: 92, Size: 100}
	p := defaults
	b, err := os.ReadFile(filepath.Join(d.dir, "preferences.json"))
	if !os.IsNotExist(err) && (err != nil || json.Unmarshal(b, &p) != nil || !p.valid()) {
		p = defaults
		d.v.Message = "偏好设置读取失败，已恢复默认值"
	}
	d.v.Prefs = p
	d.v.Overlay.Hidden = p.Hidden && !d.v.Overlay.Preview
	d.v.HasVoice = d.audio.Output != nil
	d.v.Build = version
}

func (d *Desktop) savePreferences(p Preferences) error {
	if !p.valid() {
		return errors.New("设置超出允许范围")
	}
	if d.dir != "" {
		root, err := os.OpenRoot(d.dir)
		if err != nil {
			return err
		}
		defer root.Close()
		b, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return err
		}
		if err = gsi.Replace(root, "preferences.json", b); err != nil {
			return err
		}
	}
	old := d.v.Prefs
	if old.Muted != p.Muted || old.Tone != p.Tone || old.Volume != p.Volume {
		d.stopAudio()
	}
	d.v.Prefs = p
	d.v.Overlay.Hidden = p.Hidden && !d.v.Overlay.Preview
	d.publish()
	return nil
}

func (d *Desktop) preference(op, value string) error {
	p := d.v.Prefs
	var err error
	switch op {
	case "theme":
		p.Theme = value
	case "welcome":
		p.Welcomed, err = strconv.ParseBool(value)
	case "cues-only":
		p.CuesOnly = !p.CuesOnly
	case "mute":
		p.Muted = !p.Muted
	case "tone":
		p.Tone = !p.Tone
	case "quit-on-close":
		p.QuitOnClose = !p.QuitOnClose
	case "volume":
		p.Volume, err = strconv.Atoi(value)
	case "size":
		p.Size, err = strconv.Atoi(value)
	case "opacity":
		p.Opacity, err = strconv.Atoi(value)
	default:
		return errors.New("未知选项")
	}
	if err != nil {
		return err
	}
	return d.savePreferences(p)
}

func (d *Desktop) stopAudio() {
	d.audio.Stop()
	if d.audition && d.audio.Output != nil {
		d.audio.Output("")
	}
	d.audition = false
}

func (d *Desktop) auditionClip(id string) error {
	if d.audio.Output == nil {
		return errors.New("当前没有可用的音频输出")
	}
	lead := 0
	if id == "lotus.prepare" {
		lead = 15
	} else if id == "rune.water.prepare" {
		lead = 20
	}
	if voicepack.Preview(reminder.Event{Resource: id, Key: reminder.Key{Lead: lead}}) == 0 {
		return errors.New("无此试听资源")
	}
	d.stopAudio()
	d.audition = d.audio.Output(id)
	if !d.audition {
		return errors.New("无法播放，请检查音频文件和输出设备")
	}
	return nil
}
