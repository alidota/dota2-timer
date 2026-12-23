package main

import (
	"log/slog"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"timer/internal/voicepack"
)

func (d *Desktop) enableAudio(dir string) {
	sound := windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
	if sound.Find() != nil {
		return
	}
	d.audio.Duration = voicepack.Preview
	d.audio.Output = func(resource string) bool {
		if resource == "" {
			sound.Call(0, 0, 0)
			return true
		}
		// Only the fixed preview catalog can reach this point.
		path, err := windows.UTF16PtrFromString(filepath.Join(dir, resource+".wav"))
		if err != nil {
			return false
		}
		const async, noDefault, fileName = 1, 2, 0x20000
		ok, _, _ := sound.Call(uintptr(unsafe.Pointer(path)), 0, async|noDefault|fileName)
		if ok == 0 {
			slog.Warn("audio unavailable", "resource", resource)
		}
		return ok != 0
	}
}
