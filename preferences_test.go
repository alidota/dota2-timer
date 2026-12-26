package main

import (
	"os"
	"path/filepath"
	"testing"
	"timer/internal/match"
	"timer/internal/voicepack"
)

func TestPreferences(t *testing.T) {
	d := Desktop{dir: t.TempDir(), emit: func(View) {}}
	d.loadPreferences()
	if d.v.Prefs.Theme != "jade" || d.v.Prefs.Welcomed {
		t.Fatal(d.v.Prefs)
	}
	for op, val := range map[string]string{"theme": "river", "welcome": "true", "opacity": "65", "volume": "35", "size": "85"} {
		if err := d.Action(op, val); err != nil {
			t.Fatal(err)
		}
	}
	restored := Desktop{dir: d.dir}
	restored.loadPreferences()
	if restored.v.Prefs != d.v.Prefs || restored.v.Prefs.Theme != "river" || !restored.v.Prefs.Welcomed {
		t.Fatal(restored.v.Prefs)
	}
	for op, val := range map[string]string{"theme": "unknown", "volume": "101", "size": "-5", "opacity": "0"} {
		if d.Action(op, val) == nil {
			t.Fatal(op)
		}
	}
	if d.v.Prefs != restored.v.Prefs {
		t.Fatal("invalid setting applied")
	}
	if err := os.WriteFile(filepath.Join(d.dir, "preferences.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	restored.loadPreferences()
	if restored.v.Prefs.Theme != "jade" {
		t.Fatal("bad fallback")
	}
}
func TestVoiceLevel(t *testing.T) {
	b := voicepack.Beep()
	low := voicepack.Adjust(b, 50)
	if len(low) != len(b) || len(low) < 44 || string(low) == string(b) {
		t.Fatal("invalid gain")
	}
	if voicepack.Adjust(b[:30], 50) != nil {
		t.Fatal("truncated")
	}
}

func TestThemeKeepsMatchAndAudio(t *testing.T) {
	d := Desktop{dir: t.TempDir(), emit: func(View) {}}
	var played []string
	d.audio.Output = func(id string) bool { played = append(played, id); return true }
	d.loadPreferences()
	d.v.Match.Connection = match.Waiting
	if d.Action("audition", "../other") == nil {
		t.Fatal("unexpected clip")
	}
	if err := d.Action("audition", "lotus.prepare"); err != nil {
		t.Fatal(err)
	}
	if err := d.Action("theme", "river"); err != nil || len(played) != 1 {
		t.Fatal(err, played)
	}
	if err := d.Action("mute", ""); err != nil || len(played) != 2 || played[1] != "" {
		t.Fatal(err, played)
	}
	d.v.Match.Connection = match.Connected
	d.v.Match.Phase = match.Active
	if err := d.Action("audition", "lotus.prepare"); err != nil {
		t.Fatal(err)
	}
	if err := d.Action("stop-audio", ""); err != nil || d.audition || played[len(played)-1] != "" {
		t.Fatal(err, played)
	}
	if err := d.Action("stop-audio", ""); err != nil || len(played) != 4 {
		t.Fatal(err, played)
	}
}

func TestCannotSaveDoesNotSwitch(t *testing.T) {
	d := Desktop{dir: filepath.Join(t.TempDir(), "missing"), emit: func(View) { t.Fatal("unexpected publish") }}
	d.loadPreferences()
	if d.Action("theme", "river") == nil || d.v.Prefs.Theme != "jade" {
		t.Fatal("uncommitted theme applied")
	}
}
