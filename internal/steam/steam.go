package steam

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Tree implements the text KeyValues subset used by Steam libraries and manifests.
type Tree struct {
	Value    string
	Children map[string]Tree
}
type lexer struct{ src string }

var invalid = errors.New("无效的 KeyValues 文件")

func (l *lexer) next() (string, byte, error) {
	for {
		l.src = strings.TrimLeft(l.src, " \r\n\t")
		if !strings.HasPrefix(l.src, "//") {
			break
		}
		_, l.src, _ = strings.Cut(l.src, "\n")
	}
	if l.src == "" {
		return "", 0, nil
	}
	s := l.src
	l.src = s[1:]
	switch s[0] {
	case '{', '}':
		return "", s[0], nil
	case '"':
		var b strings.Builder
		for len(l.src) > 0 {
			c := l.src[0]
			l.src = l.src[1:]
			if c == '"' {
				return b.String(), 'v', nil
			}
			if c == '\\' && len(l.src) > 0 && (l.src[0] == '\\' || l.src[0] == '"') {
				c = l.src[0]
				l.src = l.src[1:]
			}
			b.WriteByte(c)
		}
		return "", 0, invalid
	default:
		n := strings.IndexAny(s, " \t\r\n{}\"")
		if n < 0 {
			n = len(s)
		}
		l.src = s[n:]
		return s[:n], 'v', nil
	}
}
func (l *lexer) parse(depth int) (Tree, error) {
	if depth > 32 {
		return Tree{}, invalid
	}
	t := Tree{Children: map[string]Tree{}}
	for {
		k, kind, e := l.next()
		if e != nil {
			return Tree{}, e
		}
		if kind == 0 && depth == 0 || kind == '}' && depth > 0 {
			return t, nil
		}
		if kind != 'v' {
			return Tree{}, invalid
		}
		k = strings.ToLower(k)
		if _, dup := t.Children[k]; dup {
			return Tree{}, invalid
		}
		v, b, e := l.next()
		if e != nil {
			return Tree{}, e
		}
		item := Tree{Value: v}
		if b == '{' {
			item, e = l.parse(depth + 1)
			if e != nil {
				return Tree{}, e
			}
		} else if b != 'v' {
			return Tree{}, invalid
		}
		t.Children[k] = item
	}
}
func read(path string) Tree {
	s, e := os.ReadFile(path)
	if e != nil {
		return Tree{}
	}
	l := lexer{strings.TrimPrefix(string(s), "\ufeff")}
	t, _ := l.parse(0)
	return t
}

type Install struct{ Steam, Game string }

func file(p string) bool     { i, e := os.Stat(p); return e == nil && i.Mode().IsRegular() }
func valid(root string) bool { return file(filepath.Join(root, "game", "bin", "win64", "dota2.exe")) }
func localAbsolute(p string) bool {
	return filepath.IsAbs(p) && !strings.HasPrefix(filepath.ToSlash(p), "//")
}
func Find(manual string) Install { return discover(manual, roots()) }
func discover(manual string, auto []string) Install {
	var found Install
	var libs []string
	var candidates []string
	if localAbsolute(manual) {
		for p := filepath.Clean(manual); p != filepath.Dir(p); p = filepath.Dir(p) {
			candidates = append(candidates, p)
			if valid(p) {
				found.Game = p
			}
		}
	}
	for _, p := range append(candidates, auto...) {
		if !localAbsolute(p) {
			continue
		}
		exe := filepath.Join(p, "steam.exe")
		if found.Steam == "" && file(exe) && (slices.Contains(auto, p) || file(filepath.Join(p, "steamapps", "libraryfolders.vdf"))) {
			found.Steam = exe
		}
		if manual != "" && !slices.Contains(candidates, p) {
			continue
		}
		apps := filepath.Join(p, "steamapps")
		libs = append(libs, p)
		for k, v := range read(filepath.Join(apps, "libraryfolders.vdf")).Children["libraryfolders"].Children {
			if _, e := strconv.Atoi(k); e != nil {
				continue
			}
			path := v.Value
			if path == "" {
				path = v.Children["path"].Value
			}
			if localAbsolute(path) {
				libs = append(libs, path)
			}
		}
	}
	for _, p := range libs {
		if found.Game != "" {
			break
		}
		apps := filepath.Join(p, "steamapps")
		m := read(filepath.Join(apps, "appmanifest_570.acf")).Children["appstate"].Children
		name := m["installdir"].Value
		if m["appid"].Value != "570" || !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
			name = "dota 2 beta"
		}
		root := filepath.Join(apps, "common", name)
		if valid(root) {
			found.Game = root
		}
	}
	return found
}
