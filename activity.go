package main

import (
	"sort"
	"time"
)

type traffic struct {
	in, out, id, rx, tx uint64
	wifi, legacy        bool
}
type linkSample struct {
	Index             uint32
	WiFi              bool
	Receive, Transmit float64
	Download, Upload  *float64
}
type networkTotals struct{ received, sent uint64 }

func (t *networkTotals) sample(prev, cur map[uint32]traffic, dt time.Duration, m M) {
	var down, up uint64
	var links []linkSample
	matched := false
	for i, v := range cur {
		link := linkSample{Index: i, WiFi: v.wifi}
		if v.rx > 0 && v.rx < 1e15 {
			link.Receive = float64(v.rx) / 1e6
		}
		if v.tx > 0 && v.tx < 1e15 {
			link.Transmit = float64(v.tx) / 1e6
		}
		if old, ok := prev[i]; ok && old.id == v.id && old.legacy == v.legacy && dt > 0 && v.in >= old.in && v.out >= old.out {
			a, b := v.in-old.in, v.out-old.out
			down += a
			up += b
			x, y := float64(a)*8e-6/dt.Seconds(), float64(b)*8e-6/dt.Seconds()
			link.Download = &x
			link.Upload = &y
			matched = true
		}
		links = append(links, link)
	}
	sort.Slice(links, func(i, j int) bool { return links[i].Index < links[j].Index })
	if matched {
		m["down"] = float64(down) * 8e-6 / dt.Seconds()
		m["up"] = float64(up) * 8e-6 / dt.Seconds()
		t.received += down
		t.sent += up
	}
	m["links"] = links
	m["received"] = t.received
	m["sent"] = t.sent
}
