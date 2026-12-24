package main

import (
	"testing"
	"time"
)

func TestNetworkHistory(t *testing.T) {
	var totals networkTotals
	prev := map[uint32]traffic{9: {id: 11, in: 1<<32 - 1}, 2: {id: 10}}
	cur := map[uint32]traffic{9: {id: 11, in: 1<<32 - 1 + 250000000, out: 50000000, rx: 2500000000, tx: ^uint64(0)}, 2: {id: 10, in: 25000000, wifi: true}}
	m := M{}
	totals.sample(prev, cur, 2*time.Second, m)
	links := m["links"].([]linkSample)
	if len(links) != 2 || !links[0].WiFi || links[1].Receive != 2500 || links[1].Transmit != 0 || *links[1].Download != 1000 || *links[1].Upload != 200 || m["down"] != 1100.0 || m["up"] != 200.0 {
		t.Fatal(m, links)
	}
	for _, v := range []traffic{{id: 11}, {id: 12, in: 1 << 35}, {id: 11, in: 1 << 35, out: 50000001, legacy: true}} {
		m = M{}
		totals.sample(cur, map[uint32]traffic{9: v}, time.Second, m)
		if m["down"] != nil || m["up"] != nil {
			t.Fatal(m)
		}
	}
	m = M{}
	totals.sample(prev, cur, 0, m)
	if m["down"] != nil {
		t.Fatal(m)
	}
	totals.sample(cur, cur, time.Second, m)
	if m["down"] != 0.0 || totals.received != 275000000 || totals.sent != 50000000 {
		t.Fatal(m)
	}
}

func TestExtendedGPU(t *testing.T) {
	base := "NVIDIA GeForce RTX 5080, 42, 55, 100, 2450, 4800, 16384, 00000000:0A:00.0"
	mid := base + ", 36, 15001, 360"
	m := gpu(mid + ", 12, 4")
	if m["fan"] != 36.0 || m["memClock"] != 15001.0 || m["powerLimit"] != 360.0 || m["encoder"] != 12.0 || m["decoder"] != 4.0 || m["pci"] != "00000000:0A:00.0" {
		t.Fatal(m)
	}
	for _, line := range []string{base, mid, base + ", N/A, 15001, [Not Supported], N/A, N/A"} {
		m = gpu(line)
		if m["load"] != 42.0 || m["encoder"] != nil || (line != mid && m["fan"] != nil) {
			t.Fatal(m)
		}
	}
}
