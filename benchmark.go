package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type summary struct {
	Game, Title                  string
	Date                         time.Time
	Seconds, Target, Count, Long int
	Avg, Worst, Coverage, Budget float64
	Low, Rare, GPU, CPU, VRAM    *float64
	Live, Recording              bool
}
type run struct {
	summary
	key       string
	intervals []float64
	until     time.Time
}
type benchmark struct {
	mu      sync.Mutex
	running *run
	history []summary
	message string
	file    string
}

var bench benchmark

func (b *benchmark) load() {
	dir, e := os.UserConfigDir()
	if e != nil {
		return
	}
	b.file = filepath.Join(dir, "Pulse", "benchmarks.json")
	if data, e := os.ReadFile(b.file); e == nil {
		var saved []summary
		if json.Unmarshal(data, &saved) == nil && len(saved) <= 10 {
			b.history = saved
		}
	}
}
func (b *benchmark) save() error {
	dir := filepath.Dir(b.file)
	if b.file == "" {
		return fmt.Errorf("no profile")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, "runs-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(b.history)
	end := f.Close()
	if e != nil {
		return e
	}
	if end != nil {
		return end
	}
	return os.Rename(f.Name(), b.file)
}
func (b *benchmark) status(now time.Time) M {
	view := M{"message": b.message, "history": b.history}
	if r := b.running; r != nil {
		view["active"] = true
		view["game"] = r.Game
		view["title"] = r.Title
		view["duration"] = r.Seconds
		view["elapsed"] = int(math.Floor(now.Sub(r.Date).Seconds()))
		view["count"] = len(r.intervals)
	}
	return view
}
func (b *benchmark) serve(w http.ResponseWriter, req *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	now := time.Now()
	var q struct {
		Action, Game    string
		Seconds, Target int
	}
	if json.NewDecoder(http.MaxBytesReader(w, req.Body, 512)).Decode(&q) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	switch q.Action {
	case "start":
		if b.running != nil {
			http.Error(w, "Already running", 409)
			return
		}
		valid := validProfile(q.Game)
		if !valid || (q.Seconds != 30 && q.Seconds != 60 && q.Seconds != 180) || q.Target < 30 || q.Target > 1000 {
			http.Error(w, "Choose a supported game first", 400)
			return
		}
		start := now.Add(5 * time.Second)
		b.running = &run{summary: summary{Game: q.Game, Date: start, Seconds: q.Seconds, Target: q.Target}, until: start}
		b.message = ""
	case "cancel":
		b.running = nil
		b.message = "Benchmark canceled."
	case "clear":
		if b.running != nil {
			http.Error(w, "Capture in progress", 409)
			return
		}
		b.history = nil
		b.message = "History cleared."
		if b.save() != nil {
			b.message = "Could not clear the file on disk."
		}
	case "status":
	default:
		http.Error(w, "Unknown request", 400)
		return
	}
	json.NewEncoder(w).Encode(b.status(now))
}
func peak(dst **float64, v any) {
	if n, ok := v.(float64); ok && (*dst == nil || n > **dst) {
		*dst = &n
	}
}

// Read each captured interval once. Pin the busiest swap chain of the selected game.
func (b *benchmark) tick(now time.Time, m M) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := b.running
	if r != nil {
		if games, ok := m["games"].(M); ok {
			if game, ok := games[r.Game].(M); ok {
				if title, ok := game["title"].(string); ok {
					r.Title = title
				}
			}
		}
	}
	if r == nil || now.Before(r.Date) {
		return
	}
	end := r.Date.Add(time.Duration(r.Seconds) * time.Second)
	cut := now
	if end.Before(now) {
		cut = end
	}
	lock.Lock()
	if r.key == "" {
		best := 0
		for key, s := range streams {
			if s.name != r.Game {
				continue
			}
			n := 0
			for i := len(s.frames) - 1; i >= 0 && !s.frames[i].t.Before(r.until); i-- {
				if s.frames[i].t.Before(cut) {
					n++
				}
			}
			if n > best {
				best = n
				r.key = key
			}
		}
	}
	if s := streams[r.key]; s != nil {
		i := sort.Search(len(s.frames), func(i int) bool { return !s.frames[i].t.Before(r.until) })
		for ; i < len(s.frames) && s.frames[i].t.Before(cut); i++ {
			if len(r.intervals) >= 2000000 {
				lock.Unlock()
				b.message = "Capture exceeded the frame limit. Try a shorter run."
				b.running = nil
				return
			}
			r.intervals = append(r.intervals, s.frames[i].ms)
		}
	}
	lock.Unlock()
	r.until = cut
	peak(&r.CPU, m["ct"])
	peak(&r.GPU, m["gt"])
	peak(&r.VRAM, m["vram"])
	if sl, ok := m["streamlabs"].(slSample); ok {
		r.Live = r.Live || sl.State == "live"
		r.Recording = r.Recording || sl.Recording == "recording"
	}
	if now.Before(end) {
		return
	}
	b.running = nil
	if len(r.intervals) < 2 {
		b.message = "No usable frames. Keep the selected game running and check PresentMon."
		return
	}
	r.finish()
	b.history = append([]summary{r.summary}, b.history...)
	if len(b.history) > 10 {
		b.history = b.history[:10]
	}
	b.message = "Benchmark complete."
	if b.save() != nil {
		b.message = "Complete. History is in memory only. Export before quitting."
	}
}
func (r *run) finish() {
	a := r.intervals
	sort.Float64s(a)
	r.Count = len(a)
	r.Worst = a[len(a)-1]
	sum := 0.0
	hits := 0
	for _, v := range a {
		sum += v
		if v > 1000.0/60 {
			r.Long++
		}
		if v <= 1000/float64(r.Target) {
			hits++
		}
	}
	r.Avg = 1000 * float64(len(a)) / sum
	r.Coverage = sum / (10 * float64(r.Seconds))
	r.Budget = 100 * float64(hits) / float64(len(a))
	low := func(divisor int) *float64 {
		n := len(a) / divisor
		if n == 0 {
			return nil
		}
		total := 0.0
		for _, v := range a[len(a)-n:] {
			total += v
		}
		fps := 1000 * float64(n) / total
		return &fps
	}
	r.Low = low(100)
	r.Rare = low(1000)
}
