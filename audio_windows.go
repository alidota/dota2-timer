package main

import (
	"golang.org/x/sys/windows"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"timer/internal/reminder"
	"timer/internal/voicepack"
	"unsafe"
)

func (d *Desktop) enableAudio(dir string) {
	sound := windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
	if sound.Find() != nil {
		return
	}
	d.audio.Duration = func(e reminder.Event) time.Duration {
		length := voicepack.Preview(e)
		if length > 0 && d.v.Prefs.Tone {
			return 120 * time.Millisecond
		}
		return length
	}
	load := func(id string) []byte {
		if len(bundledVoice) > 0 {
			return []byte(bundledVoice[id])
		}
		path := filepath.Join(dir, id+".wav")
		if stat, err := os.Stat(path); err != nil || !stat.Mode().IsRegular() || stat.Size() > 2<<20 {
			return nil
		}
		raw, _ := os.ReadFile(path)
		return raw
	}
	// Keep asynchronous playback pinned until PlaySoundW has stopped it.
	var pin runtime.Pinner
	d.audio.Output = func(resource string) bool {
		sound.Call(0, 0, 0)
		pin.Unpin()
		if resource == "" {
			return true
		}
		var clip []byte
		volume := d.v.Prefs.Volume
		switch {
		case d.v.Prefs.Tone:
			clip = voicepack.Adjust(voicepack.Beep(), volume)
		case resource == voicepack.TormentorNight:
			first, second := load("tormentor.execute"), load("night.execute")
			clip = voicepack.Join(first, second, volume)
			if len(clip) == 0 {
				clip = voicepack.Adjust(first, volume)
			}
			if len(clip) == 0 {
				clip = voicepack.Adjust(second, volume)
			}
		case resource == voicepack.Combined:
			clip = voicepack.Join(load("rune.power.prepare"), load("wisdom.execute"), volume)
			if len(clip) == 0 {
				clip = voicepack.Join(voicepack.Beep(), load("wisdom.execute"), volume)
			}
		default:
			id := voicepack.Recording(resource)
			clip = voicepack.Adjust(load(id), volume)
			if len(clip) == 0 && (id == "rune.water.prepare" || id == "rune.power.prepare") {
				clip = voicepack.Adjust(voicepack.Beep(), volume)
			}
		}
		if len(clip) == 0 {
			return false
		}
		pin.Pin(&clip[0])
		const async, noDefault, memory = 1, 2, 4
		ok, _, _ := sound.Call(uintptr(unsafe.Pointer(&clip[0])), 0, async|noDefault|memory)
		if ok == 0 {
			pin.Unpin()
			slog.Warn("audio unavailable", "resource", resource)
		}
		return ok != 0
	}
}
