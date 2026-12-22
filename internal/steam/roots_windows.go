package steam

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"unsafe"
)

func roots() []string {
	var out []string
	for _, r := range []struct {
		h    registry.Key
		name string
		view uint32
	}{{registry.CURRENT_USER, "SteamPath", 0}, {registry.LOCAL_MACHINE, "InstallPath", registry.WOW64_32KEY}, {registry.LOCAL_MACHINE, "InstallPath", registry.WOW64_64KEY}} {
		k, e := registry.OpenKey(r.h, `SOFTWARE\Valve\Steam`, registry.QUERY_VALUE|r.view)
		if e != nil {
			continue
		}
		s, _, e := k.GetStringValue(r.name)
		k.Close()
		if e == nil {
			out = append(out, filepath.FromSlash(s))
		}
	}
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "SystemDrive"} {
		out = append(out, filepath.Join(os.Getenv(v), "Steam"))
	}
	return out
}
func Running() (bool, error) {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false, e
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = windows.Process32First(h, &p); e == nil; e = windows.Process32Next(h, &p) {
		if windows.UTF16ToString(p.ExeFile[:]) == "dota2.exe" {
			return true, nil
		}
	}
	if errors.Is(e, windows.ERROR_NO_MORE_FILES) {
		return false, nil
	}
	return false, e
}
