package main

import (
	"math"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBenchmark(t *testing.T) {
	old := streams
	defer func() { streams = old }()
	start := time.Now()
	b := benchmark{file: filepath.Join(t.TempDir(), "benchmarks.json")}
	b.running = &run{summary: summary{Game: "Geometry Dash", Date: start, Seconds: 30, Target: 480}, until: start}
	s := &stream{name: "Geometry Dash"}
	streams = map[string]*stream{"gd": s, "other": {name: "Roblox", frames: []frame{{start, 500}}}}
	s.frames = append(s.frames, frame{start.Add(-time.Millisecond), 400})
	for i := 0; i < 1000; i++ {
		v := 2.0
		if i == 999 {
			v = 22
		}
		s.frames = append(s.frames, frame{start.Add(time.Duration(i) * time.Millisecond), v})
	}
	s.frames = append(s.frames, frame{start.Add(30 * time.Second), 500})
	b.tick(start.Add(500*time.Millisecond), M{"ct": 52.0, "streamlabs": slSample{Recording: "recording"}})
	b.tick(start.Add(time.Second), M{"ct": 47.0})
	b.tick(start.Add(30*time.Second), M{"vram": 4096.0})
	if len(b.history) != 1 {
		t.Fatal("missing result")
	}
	r := b.history[0]
	if r.Count != 1000 || r.Long != 1 || r.Worst != 22 || math.Abs(r.Avg-1000000.0/2020) > .001 || *r.Low != 250 || *r.Rare != 1000.0/22 || !r.Recording || *r.CPU != 52 || r.GPU != nil || r.Budget != 99.9 {
		t.Fatal(r)
	}
}
func TestNoFrames(t *testing.T) {
	now := time.Now()
	b := benchmark{running: &run{summary: summary{Game: "missing", Date: now, Seconds: 30}, until: now}}
	b.tick(now.Add(time.Minute), M{})
	if b.running != nil || len(b.history) != 0 || b.message == "" {
		t.Fatal("missing capture status")
	}
}
func TestBenchmarkControls(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	b := benchmark{}
	b.load()
	call := func(body string) int {
		w := httptest.NewRecorder()
		b.serve(w, httptest.NewRequest("POST", "/benchmark", strings.NewReader(body)))
		return w.Code
	}
	start := `{"action":"start","game":"Roblox","seconds":60,"target":480}`
	if call(start) != 200 || call(start) != 409 || call(`{"action":"clear"}`) != 409 || call(`{"action":"cancel"}`) != 200 || b.running != nil {
		t.Fatal("start and cancel")
	}
	if call(`{"action":"start","game":"bad","seconds":30,"target":144}`) != 400 {
		t.Fatal("unknown game")
	}
	b.history = []summary{{Game: "Roblox", Count: 500}}
	if b.save() != nil {
		t.Fatal("save")
	}
	var other benchmark
	other.load()
	if len(other.history) != 1 || other.history[0].Count != 500 {
		t.Fatal("history lost")
	}
	if call(`{"action":"clear"}`) != 200 {
		t.Fatal("clear")
	}
	other.load()
	if len(other.history) != 0 {
		t.Fatal("history retained")
	}
}
