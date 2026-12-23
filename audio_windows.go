package main

import (
	"golang.org/x/sys/windows"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"timer/internal/voicepack"
	"unsafe"
)

func (d *Desktop) enableAudio(dir string) {
	sound := windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
	if sound.Find() != nil {
		return
	}
	d.audio.Duration = voicepack.Preview
	// Keep asynchronous playback pinned until PlaySoundW has stopped it.
	var pin runtime.Pinner
	d.audio.Output = func(resource string) bool {
		sound.Call(0, 0, 0)
		pin.Unpin()
		if resource == "" {
			return true
		}
		var raw []byte
		switch {
		case d.v.Prefs.Tone:
			raw = voicepack.Beep()
		case len(bundledVoice) > 0:
			raw = []byte(bundledVoice[resource])
		default:
			path := filepath.Join(dir, resource+".wav")
			if stat, err := os.Stat(path); err != nil || !stat.Mode().IsRegular() || stat.Size() > 2<<20 {
				return false
			}
			raw, _ = os.ReadFile(path)
		}
		clip := voicepack.Adjust(raw, d.v.Prefs.Volume)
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
