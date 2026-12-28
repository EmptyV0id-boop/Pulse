package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionRollover(t *testing.T) {
	for _, pair := range [][2]string{{"1.9.0", "2.0.0"}, {"1.22.0", "3.2.0"}, {"3.9.12", "4.0.0"}, {"4.0.9", "4.0.10"}} {
		old, next := pair[0], pair[1]
		if !newer("v"+next, old) || newer("v"+old, next) {
			t.Fatalf("incorrect ordering for %s and %s", old, next)
		}
	}
}

func TestRelease(t *testing.T) {
	for _, tag := range []string{"v1.3.0", "v1.2.9", "v1.4.0-beta", "v1.04.0", "../../"} {
		if newer(tag, "1.3.0") {
			t.Fatal(tag)
		}
	}
	if !newer("v1.10.0", "1.3.0") {
		t.Fatal("numeric ordering")
	}
	raw := "hello"
	a := asset{"Pulse.exe", fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(raw))), 5, releaseBase + "v1.4.0/Pulse.exe"}
	r := release{Tag: "v1.4.0", Assets: []asset{a}}
	if _, e := r.binary(); e != nil {
		t.Fatal(e)
	}
	for _, input := range []string{raw, "hell0", "hell", "hello!"} {
		if (verify(io.Discard, strings.NewReader(input), a) == nil) != (input == raw) {
			t.Fatal(input)
		}
	}
	r.Assets[0].URL = "https://example.com/Pulse.exe"
	if _, e := r.binary(); e == nil {
		t.Fatal("foreign URL")
	}
}
func TestRollback(t *testing.T) {
	d := t.TempDir()
	target := filepath.Join(d, "Pulse.exe")
	tmp := target + ".tmp"
	os.WriteFile(target, []byte("old"), 0600)
	os.WriteFile(tmp, []byte("new"), 0600)
	if swap(target, tmp, func(string) error { return errors.New("cannot start") }) == nil {
		t.Fatal("expected error")
	}
	if b, _ := os.ReadFile(target); string(b) != "old" {
		t.Fatal("restore")
	}
	os.WriteFile(tmp, []byte("new"), 0600)
	if err := swap(target, tmp, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(target + ".previous"); string(b) != "old" {
		t.Fatal("backup")
	}
}
func TestSettings(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	w := httptest.NewRecorder()
	settings(w, httptest.NewRequest("POST", "/prefs", strings.NewReader(`{"Game":"Roblox","Target":"480","Temp":"85","Range":"60","Color":"#ad91ff","Compact":true,"password":"private"}`)))
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	settings(w, httptest.NewRequest("GET", "/prefs", nil))
	if !strings.Contains(w.Body.String(), `"Compact":true`) || !strings.Contains(w.Body.String(), "Roblox") || strings.Contains(w.Body.String(), "private") {
		t.Fatal("preferences")
	}
}
