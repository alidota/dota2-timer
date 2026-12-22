package steam

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLibraries(t *testing.T) {
	root, lib := t.TempDir(), t.TempDir()
	write := func(p, s string) {
		t.Helper()
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(filepath.Join(root, "steam.exe"), "")
	game := filepath.Join(lib, "steamapps", "common", "Dota Test")
	exe := filepath.Join(game, "game", "bin", "win64", "dota2.exe")
	write(exe, "")
	write(filepath.Join(lib, "steamapps", "appmanifest_570.acf"), `"AppState" {appid "570" installdir "Dota Test"}`)
	for _, v := range []string{`%q`, `{ path %q apps {570 1} }`} {
		write(filepath.Join(root, "steamapps", "libraryfolders.vdf"), fmt.Sprintf("// comment\nLibraryFolders { 1 "+v+" }", lib))
		for _, p := range []string{"", root, lib, game, filepath.Dir(exe)} {
			if got := discover(p, []string{root}); got.Game != game || got.Steam == "" {
				t.Fatal(got)
			}
		}
	}
}
