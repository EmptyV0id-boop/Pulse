package main

import "sort"

// Mach reports user, system, idle and nice ticks for each CPU.
func corePercent(prev, cur []uint32) []*float64 {
	if len(prev) != len(cur) || len(cur)%4 != 0 {
		return nil
	}
	values := make([]*float64, len(cur)/4)
	for i := range values {
		var total, idle uint64
		for j := 0; j < 4; j++ {
			k := 4*i + j
			n := uint64(cur[k] - prev[k])
			total += n
			if j == 2 {
				idle = n
			}
		}
		if total > 0 && total < 1000000 {
			p := 100 * float64(total-idle) / float64(total)
			values[i] = &p
		}
	}
	return values
}

type adapter struct {
	Name             string
	Download, Upload *float64
}
type octets struct{ rx, tx uint32 }
type trafficLog struct {
	last   map[string]octets
	rx, tx uint64
}

func byteDelta(x, y uint32) (uint64, bool) {
	// Legacy getifaddrs counters wrap at 4 GiB. Reject other backwards jumps.
	if y < x && !(x >= 0xc0000000 && y < 0x40000000) {
		return 0, false
	}
	return uint64(y - x), true
}
func (t *trafficLog) observe(now map[string]octets, dt float64, m map[string]any) {
	links := []adapter{}
	var rx, tx uint64
	matched := false
	for name, v := range now {
		l := adapter{Name: name}
		if old, ok := t.last[name]; ok && dt > 0 && dt < 6 {
			a, okA := byteDelta(old.rx, v.rx)
			b, okB := byteDelta(old.tx, v.tx)
			if okA && okB {
				x, y := float64(a)/dt, float64(b)/dt
				l.Download = &x
				l.Upload = &y
				rx += a
				tx += b
				matched = true
			}
		}
		links = append(links, l)
	}
	if matched {
		m["down"] = float64(rx) / dt
		m["up"] = float64(tx) / dt
		t.rx += rx
		t.tx += tx
	}
	sort.Slice(links, func(i, j int) bool { return links[i].Name < links[j].Name })
	m["links"] = links
	m["received"] = t.rx
	m["sent"] = t.tx
	t.last = now
}
func diskRates(old, cur []int64, dt float64, m map[string]any) {
	if dt <= 0 || dt >= 6 || len(old) != len(cur) {
		return
	}
	for i, key := range []string{"read", "write", "reads", "writes"} {
		if i < len(cur) && old[i] >= 0 && cur[i] >= old[i] {
			m[key] = float64(cur[i]-old[i]) / dt
		}
	}
	for i, k := range []string{"readMS", "writeMS"} {
		if len(cur) > 5 && old[i+2] >= 0 && cur[i+2] > old[i+2] && old[i+4] >= 0 && cur[i+4] >= old[i+4] {
			n := float64(cur[i+4]-old[i+4]) / float64(cur[i+2]-old[i+2]) / 1e6
			if n > 0 {
				m[k] = n
			}
		}
	}
}
