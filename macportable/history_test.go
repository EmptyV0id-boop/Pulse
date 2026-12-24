package main

import "testing"

func TestCoreHistory(t *testing.T) {
	vals := corePercent(make([]uint32, 12), []uint32{1, 1, 6, 0, 4, 0, 0, 0, 0, 0, 0, 0})
	if len(vals) != 3 || *vals[0] != 25 || *vals[1] != 100 || vals[2] != nil || corePercent(nil, []uint32{1, 2, 3, 4}) != nil {
		t.Fatal(vals)
	}
}
func TestTraffic(t *testing.T) {
	var log trafficLog
	m := map[string]any{}
	log.observe(map[string]octets{"en0": {0xfffffff0, 100}, "en1": {20, 5}}, 1, m)
	if m["down"] != nil {
		t.Fatal(m)
	}
	log.observe(map[string]octets{"en0": {16, 120}, "en1": {28, 5}, "en3": {2000, 2000}}, 2, m)
	if m["down"] != 20.0 || m["up"] != 10.0 || log.rx != 40 || log.tx != 20 {
		t.Fatal(m)
	}
	m = map[string]any{}
	log.observe(map[string]octets{"en0": {0, 0}}, 1, m)
	log.observe(map[string]octets{"en0": {900, 900}}, 9, m)
	if m["down"] != nil || log.rx != 40 {
		t.Fatal(m)
	}
}
func TestDiskHistory(t *testing.T) {
	m := map[string]any{}
	diskRates([]int64{100, 500, 40, 10, 4000, -1}, []int64{2100, 300, 44, 10, 8004000, -1}, 2, m)
	if m["read"] != 1000.0 || m["write"] != nil || m["readMS"] != 2.0 || m["reads"] != 2.0 || m["writeMS"] != nil {
		t.Fatal(m)
	}
}
