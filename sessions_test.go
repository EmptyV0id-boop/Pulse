package main

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSessionReport(t *testing.T) {
	old := streams
	defer func() { streams = old }()
	start := time.Now()
	frames := []frame{}
	for i, v := range []float64{2, 2.1, 5, 17, 18, 19, 20, 21, 70} {
		frames = append(frames, frame{start.Add(time.Duration(i) * time.Millisecond), v})
	}
	streams = map[string]*stream{
		"first":      {name: "Test.exe", pid: "12", frames: frames},
		"secondary":  {name: "Test.exe", pid: "12", frames: []frame{{start, 999}}},
		"background": {name: "Test.exe", pid: "13", frames: frames},
	}
	m := M{"games": M{"Test.exe": M{"title": "Demo"}}, "load": 89.0, "ct": 58.0, "streamlabs": slSample{Recording: "recording"}}
	b := sessionBook{}
	b.tick(start.Add(5*time.Millisecond), 12, "Test.exe", m)
	b.tick(start.Add(time.Second), 12, "Test.exe", m)
	b.tick(start.Add(2*time.Second), 12, "Test.exe", m)
	r := b.list[0]
	if r.Count != 9 || r.Within[480] != 1 || r.Within[60] != 3 || r.Long != 6 || len(r.Spikes) != 5 || r.Worst != 70 || r.Spikes[4].MS != 18 || !r.Spikes[0].Recording || *r.Spikes[0].GPU != 89 || r.GPU != nil || *r.CPU != 58 || r.Title != "Demo" {
		t.Fatal(r)
	}
	b.tick(start.Add(3*time.Second), 0, "", m)
	if b.active != 0 || len(b.list) != 1 {
		t.Fatal("lost report")
	}
	for i := 1; i <= 6; i++ {
		now := start.Add(time.Duration(3+i) * time.Second)
		streams["new"] = &stream{name: "Test.exe", pid: strconv.Itoa(i), frames: []frame{{now, 5}}}
		b.tick(now, uint32(i), "Test.exe", m)
	}
	if len(b.list) != 5 || b.list[0].ID != 7 {
		t.Fatal("retention")
	}
	req := httptest.NewRequest("POST", "/sessions", nil)
	w := httptest.NewRecorder()
	b.serve(w, req)
	if w.Code != 403 || len(b.list) != 5 {
		t.Fatal("unprotected clear")
	}
	w = httptest.NewRecorder()
	b.serve(w, httptest.NewRequest("GET", "/sessions", nil))
	if strings.Contains(w.Body.String(), "Test.exe") {
		t.Fatal("raw process exposed")
	}
	req.Header.Set("X-Pulse", "1")
	b.serve(httptest.NewRecorder(), req)
	if len(b.list) != 0 {
		t.Fatal("clear failed")
	}
}

func TestTimelineHistory(t *testing.T) {
	old := streams
	defer func() { streams = old }()
	b := sessionBook{}
	start := time.Now()
	s := &stream{name: "Demo", pid: "10"}
	streams = map[string]*stream{"test": s}
	for i := 0; i <= timelineLimit; i++ {
		now := start.Add(time.Duration(i) * time.Second)
		s.frames = []frame{{now.Add(-time.Millisecond), 2}, {now, 18}}
		b.tick(now, 10, "Demo", M{"cpu": 12.0, "gt": 60.0, "streamlabs": slSample{State: "live"}})
	}
	r := b.list[0]
	if len(r.Timeline) != timelineLimit || !r.Timeline[0].At.Equal(start.Add(time.Second)) || r.Count != 2*(timelineLimit+1) {
		t.Fatal("rolling sample retention")
	}
	pt := r.Timeline[0]
	if pt.MS != 18 || pt.Count != 2 || pt.Long != 1 || pt.TotalMS != 20 || !pt.Live || *pt.CPU != 12 || pt.GPU != nil || *pt.GPUC != 60 {
		t.Fatal(pt)
	}
	if !validTarget("165") || validTarget("0") || r.Within[360] != 301 || r.Within[540] != 0 {
		t.Fatal("target budgets")
	}
	w := httptest.NewRecorder()
	b.serve(w, httptest.NewRequest("GET", "/sessions", nil))
	if !strings.Contains(w.Body.String(), `"Timeline":[{"At"`) || !strings.Contains(w.Body.String(), `"CPU":12`) {
		t.Fatal("missing sample data")
	}
}
