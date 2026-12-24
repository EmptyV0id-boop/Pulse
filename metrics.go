package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type M map[string]any

var games = map[string]string{
	"bodycam-win64-shipping.exe":        "Bodycam",
	"bodycam.exe":                       "Bodycam",
	"robloxplayerbeta.exe":              "Roblox",
	"windows10universal.exe":            "Roblox",
	"geometrydash.exe":                  "Geometry Dash",
	"fortniteclient-win64-shipping.exe": "Fortnite",
	"javaw.exe":                         "Minecraft (Java)",
	"minecraft.windows.exe":             "Minecraft (Bedrock)",
}

type frame struct {
	t  time.Time
	ms float64
}
type stream struct {
	discovered bool
	pid        string
	name       string
	frames     []frame
}

var streams = map[string]*stream{}
var lock sync.Mutex
var state = "PresentMon.exe missing"

// PresentMon 2.3.1 uses msBetweenPresents for v1 and MsBetweenPresents for v2.
func capture(r io.Reader) {
	c := csv.NewReader(r)
	c.FieldsPerRecord = -1
	c.TrimLeadingSpace = true
	app, pid, chain, interval := -1, -1, -1, -1
	for {
		row, e := c.Read()
		if e == io.EOF {
			return
		}
		if e != nil {
			if _, badRow := e.(*csv.ParseError); badRow {
				continue
			}
			return
		}
		if len(row) == 0 {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(row[0], "\ufeff")), "application") {
			app, pid, chain, interval = 0, -1, -1, -1
			for i, k := range row {
				switch strings.ToLower(strings.TrimSpace(k)) {
				case "processid":
					pid = i
				case "swapchainaddress":
					chain = i
				case "msbetweenpresents":
					interval = i
				}
			}
			if interval < 0 {
				lock.Lock()
				state = "PresentMon header has no msBetweenPresents field. Check the console version."
				lock.Unlock()
			}
			continue
		}
		get := func(i int) string {
			if i < 0 || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		exe := filepath.Base(strings.ReplaceAll(get(app), "\\", "/"))
		ms, _ := strconv.ParseFloat(get(interval), 64)
		if !(ms > 0 && ms < 60000) {
			continue
		}
		process := get(pid)
		key := process + ":" + get(chain) + ":" + exe
		lock.Lock()
		s := streams[key]
		if s == nil {
			name := admit(exe, process)
			if name == "" || len(streams) >= 256 {
				lock.Unlock()
				continue
			}
			s = &stream{name: name, pid: process, discovered: games[strings.ToLower(exe)] == ""}
			streams[key] = s
		}
		s.frames = append(s.frames, frame{time.Now(), ms})
		lock.Unlock()
	}
}

// Keep bounded diagnostics in memory. Never write game frame data to disk.
type diagnosticTail struct{ text string }

func (d *diagnosticTail) Write(p []byte) (int, error) {
	d.text += string(p)
	if len(d.text) > 8192 {
		d.text = d.text[len(d.text)-8192:]
	}
	return len(p), nil
}
func exitMessage(code int, raw string) string {
	msg := strings.Join(strings.Fields(strings.ReplaceAll(raw, "\x00", "")), " ")
	if i := strings.LastIndex(strings.ToLower(msg), "error:"); i >= 0 {
		msg = msg[i:]
	}
	if strings.Contains(strings.ToLower(msg), "access denied") || strings.Contains(strings.ToLower(msg), "access is denied") {
		return fmt.Sprintf("PresentMon exit %d · Access denied. Windows blocked the trace. See Settings.", code)
	}
	if msg == "" {
		msg = "No error details were returned."
	}
	if len(msg) > 220 {
		msg = msg[:220] + "…"
	}
	return fmt.Sprintf("PresentMon exit %d · %s", code, msg)
}
func frames(now time.Time) M {
	lock.Lock()
	defer lock.Unlock()
	out := M{}
	counts := map[string]int{}
	for k, s := range streams {
		a := s.frames
		for len(a) > 0 && now.Sub(a[0].t) > 60*time.Second {
			a = a[1:]
		}
		s.frames = a
		if len(a) == 0 || now.Sub(a[len(a)-1].t) > 5*time.Second {
			delete(streams, k)
			continue
		}
		var sum float64
		n := 0
		for i := len(a) - 1; i >= 0 && now.Sub(a[i].t) <= 1500*time.Millisecond; i-- {
			sum += a[i].ms
			n++
		}
		if n == 0 || !s.ready() {
			continue
		}
		// For multiple instances, prefer the foreground, then the retained
		// process, then the busiest swap chain within that process.
		priority := func(id string) int {
			if id == foreground && id != "0" {
				return 2
			}
			if id == followed.id && followed.name == s.name {
				return 1
			}
			return 0
		}
		if prev, ok := out[s.name].(M); ok {
			prior := priority(prev["pid"].(string))
			rank := priority(s.pid)
			if rank < prior || (rank == prior && n <= counts[s.name]) {
				continue
			}
		}
		counts[s.name] = n
		result := M{"pid": s.pid, "fps": 1000 * float64(n) / sum, "ms": sum / float64(n)}
		times := make([]float64, len(a))
		for i, f := range a {
			times[i] = f.ms
		}
		sort.Float64s(times)
		for _, p := range []int{100, 1000} {
			if len(a) >= p {
				var slow float64
				num := len(a) / p
				for _, t := range times[len(a)-num:] {
					slow += t
				}
				result[strconv.Itoa(p)] = 1000 * float64(num) / slow
			}
		}
		out[s.name] = result
	}
	return M{"games": out, "pm": state}
}
func gpu(line string) M {
	row, e := csv.NewReader(strings.NewReader(line)).Read()
	m := M{}
	if e != nil || (len(row) != 7 && len(row) != 8 && len(row) != 11 && len(row) != 13) {
		return m
	}
	m["gpu"] = row[0]
	if len(row) >= 8 {
		m["pci"] = strings.TrimSpace(row[7])
	}
	for i, key := range []string{"load", "gt", "watts", "clock", "vram", "total", "", "fan", "memClock", "powerLimit", "encoder", "decoder"} {
		if key == "" || i+1 >= len(row) {
			continue
		}
		x, e := strconv.ParseFloat(strings.TrimSpace(row[i+1]), 64)
		if e == nil && x >= 0 && !math.IsInf(x, 0) {
			m[key] = x
		}
	}
	return m
}

type Node struct {
	Text, Value, SensorId, Type string
	Children                    []Node
}

var number = regexp.MustCompile("[0-9]+([.,][0-9]+)?")

func sensors(n Node, m M) {
	id := strings.ToLower(n.SensorId)
	name := strings.ToLower(n.Text)
	v, e := strconv.ParseFloat(strings.Replace(number.FindString(n.Value), ",", ".", 1), 64)
	if e == nil && strings.Contains(id, "cpu/") {
		if strings.Contains(id, "/temperature/") && tempPriority(name) > 0 {
			if strings.Contains(n.Value, "°F") {
				v = (v - 32) / 1.8
			}
			m["ct"] = v
		}
		if strings.Contains(id, "/power/") && strings.Contains(name, "package") {
			m["cw"] = v
		}
	}
	for _, child := range n.Children {
		sensors(child, m)
	}
}

// Only compare the foreground PID with streams that passed the game filter.
func focusedGame(pid uint32, now time.Time) string {
	if pid == 0 {
		return ""
	}
	lock.Lock()
	defer lock.Unlock()
	id := strconv.FormatUint(uint64(pid), 10)
	for _, s := range streams {
		if s.pid == id && len(s.frames) > 0 && s.ready() && now.Sub(s.frames[len(s.frames)-1].t) <= 1500*time.Millisecond {
			return s.name
		}
	}
	return ""
}
