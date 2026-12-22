package gsi

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	d := t.TempDir()
	token, e := Token(d)
	if e != nil {
		t.Fatal(e)
	}
	if again, err := Token(d); err != nil || again != token {
		t.Fatal("token not persistent", err)
	}
	check := func(op string, want SetupStatus) {
		t.Helper()
		got, e := Configure(d, token, op)
		if got != want || e != nil {
			t.Fatal(got, e)
		}
	}
	check("check", Missing)
	check("install", Ready)
	path := filepath.Join(d, name)
	other := path + ".other"
	if e = os.WriteFile(other, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"bad", "http://" + Address + "/wrong", token + "x"} {
		if e = os.WriteFile(path, []byte(bad), 0600); e != nil {
			t.Fatal(e)
		}
		check("check", Invalid)
		check("install", Ready)
		check("check", Ready)
	}
	check("remove", Missing)
	check("check", Missing)
	if b, _ := os.ReadFile(other); string(b) != "keep" {
		t.Fatal("unrelated configuration changed")
	}
}
func TestHTTP(t *testing.T) {
	n := 0
	s := Server("key", func(Packet) { n++ })
	for _, c := range []struct {
		method, body string
		code         int
	}{
		{"GET", "", 405}, {"POST", "{", 400}, {"POST", "{}", 403}, {"POST", strings.Repeat("a", 131073), 413}, {"POST", `{"auth":{"token":"key"},"new":true}`, 200}} {
		r := httptest.NewRequest(c.method, "/", strings.NewReader(c.body))
		w := httptest.NewRecorder()
		s.Handler.ServeHTTP(w, r)
		if w.Code != c.code {
			t.Fatal(w.Code)
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
}
