package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type spike struct {
	At              time.Time
	MS              float64
	GPU, CPU, VRAM  *float64
	Live, Recording bool
}

// Retain bounded per-sample data, never the full frame stream.
const timelineLimit = 300

type snapshotPoint struct {
	spike
	Count, Long int
	TotalMS     float64
	CPUC, GPUC  *float64
}

type sessionReport struct {
	Timeline        []snapshotPoint
	ID              int
	Title           string
	Start, Last     time.Time
	Count, Long     int
	TotalMS, Worst  float64
	Within          map[int]int
	CPU, GPU, VRAM  *float64
	Spikes          []spike
	Live, Recording bool
	key             string
}

type sessionBook struct {
	mu           sync.Mutex
	next, active int
	since        time.Time
	list         []*sessionReport
}

var sessions sessionBook

// Take a non-overlapping window of intervals from the busiest presenting
// chain of the foreground process. Never count a background game.
func foregroundBatch(pid uint32, name string, from, to time.Time) []frame {
	lock.Lock()
	defer lock.Unlock()
	id := strconv.FormatUint(uint64(pid), 10)
	var best []frame
	for _, s := range streams {
		if s.name != name || s.pid != id || !s.ready() {
			continue
		}
		a := s.frames
		i := sort.Search(len(a), func(i int) bool { return a[i].t.After(from) })
		j := sort.Search(len(a), func(i int) bool { return a[i].t.After(to) })
		if j-i > len(best) {
			best = a[i:j]
		}
	}
	// The reader appends only. Existing elements are immutable.
	return best
}

func (b *sessionBook) tick(now time.Time, pid uint32, name string, m M) {
	b.mu.Lock()
	defer b.mu.Unlock()
	from := b.since
	b.since = now
	b.active = 0
	if name == "" || pid == 0 || !now.After(from) {
		return
	}
	if now.Sub(from) > 2*time.Second {
		from = now.Add(-time.Second)
	}
	a := foregroundBatch(pid, name, from, now)
	if len(a) == 0 {
		return
	}
	key := strconv.FormatUint(uint64(pid), 10) + ":" + name
	var r *sessionReport
	for i, item := range b.list {
		if item.key == key {
			r = item
			copy(b.list[1:i+1], b.list[:i])
			b.list[0] = r
			break
		}
	}
	if r == nil {
		b.next++
		r = &sessionReport{ID: b.next, Start: a[0].t, key: key, Within: make(map[int]int)}
		for _, hz := range refreshTargets {
			r.Within[hz] = 0
		}
		if !strings.HasSuffix(strings.ToLower(name), ".exe") {
			r.Title = name
		}
		b.list = append([]*sessionReport{r}, b.list...)
		if len(b.list) > 5 {
			b.list = b.list[:5]
		}
	}
	b.active = r.ID
	games, _ := m["games"].(M)
	if game, ok := games[name].(M); ok {
		if title, _ := game["title"].(string); title != "" {
			r.Title = title
		}
	}
	r.Last = a[len(a)-1].t
	peak(&r.CPU, m["ct"])
	peak(&r.GPU, m["gt"])
	peak(&r.VRAM, m["vram"])
	sl, _ := m["streamlabs"].(slSample)
	live, rec := sl.State == "live", sl.Recording == "recording"
	r.Live = r.Live || live
	r.Recording = r.Recording || rec
	point := snapshotPoint{Count: len(a)}
	point.At, point.Live, point.Recording = r.Last, live, rec
	peak(&point.GPU, m["load"])
	peak(&point.CPU, m["cpu"])
	peak(&point.VRAM, m["vram"])
	peak(&point.CPUC, m["ct"])
	peak(&point.GPUC, m["gt"])
	for _, f := range a {
		point.TotalMS += f.ms
		point.MS = max(point.MS, f.ms)
		r.Count++
		r.TotalMS += f.ms
		if f.ms > r.Worst {
			r.Worst = f.ms
		}
		for hz := range r.Within {
			if f.ms <= 1000/float64(hz) {
				r.Within[hz]++
			}
		}
		if f.ms <= 1000.0/60 {
			continue
		}
		r.Long++
		point.Long++
		if len(r.Spikes) == 5 && r.Spikes[4].MS >= f.ms {
			continue
		}
		event := point.spike
		event.At, event.MS = f.t, f.ms
		r.Spikes = append(r.Spikes, event)
		sort.SliceStable(r.Spikes, func(i, j int) bool { return r.Spikes[i].MS > r.Spikes[j].MS })
		if len(r.Spikes) > 5 {
			r.Spikes = r.Spikes[:5]
		}
	}
	r.Timeline = append(r.Timeline, point)
	if len(r.Timeline) > timelineLimit {
		r.Timeline = r.Timeline[1:]
	}
}

func (b *sessionBook) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && (r.Method != "POST" || r.Header.Get("X-Pulse") != "1") {
		http.Error(w, "Forbidden", 403)
		return
	}
	b.mu.Lock()
	if r.Method == "POST" {
		b.list = nil
		b.active = 0
		b.since = time.Now()
	}
	data, err := json.Marshal(M{"active": b.active, "reports": b.list})
	b.mu.Unlock()
	if err != nil {
		http.Error(w, "Session data unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
