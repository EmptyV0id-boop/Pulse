package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestWindowsProductTitle(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if title := lookupTitle(filepath.Base(exe), strconv.Itoa(os.Getpid())); title != "Pulse" {
		t.Fatalf("embedded product name = %q", title)
	}
}

// Simulate consecutive dashboard ticks without relying on disk timing.
func TestTitleWaitsForMetadata(t *testing.T) {
	l := &titleLookup{make(chan titleRequest, 4), make(chan titleResult, 4), make(map[titleRequest]string)}
	tick := func(pid string, want string) {
		game := M{"pid": pid, "fps": 165}
		l.apply(M{"BALDI.exe": game})
		got, _ := game["title"].(string)
		if got != want || game["fps"] != 165 {
			t.Fatalf("want %q with FPS, got %v", want, game)
		}
	}
	tick("12", "")
	tick("12", "")
	if len(l.jobs) != 1 {
		t.Fatal("duplicate request")
	}
	l.results <- titleResult{<-l.jobs, "Baldi's Basics Classic Remastered"}
	tick("12", "Baldi's Basics Classic Remastered")
	tick("13", "")
	l.results <- titleResult{<-l.jobs, ""}
	tick("13", "")
}
