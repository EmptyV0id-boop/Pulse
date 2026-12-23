package main

import (
	"regexp"
	"strconv"
)

var gpuInstance = regexp.MustCompile(`(?i)^pid_([0-9]+)_luid_0x([a-f0-9]{1,8})_0x([a-f0-9]{1,8})_phys_0(?:#[0-9]+)?$`)

// PDH puts the high half of the LUID first. Never add two samples for
// the same process or mix adapters, even on a hybrid GPU system.
func onAdapter(items []memoryCounter, luid uint64) []memoryCounter {
	if luid == 0 {
		return nil
	}
	unique := map[uint32]memoryCounter{}
	for _, item := range items {
		m := gpuInstance.FindStringSubmatch(item.name)
		if m == nil || item.value <= 0 {
			continue
		}
		id, err := strconv.ParseUint(m[1], 10, 32)
		if err != nil || id == 0 {
			continue
		}
		hi, _ := strconv.ParseUint(m[2], 16, 32)
		lo, _ := strconv.ParseUint(m[3], 16, 32)
		if hi<<32|lo != luid {
			continue
		}
		pid := uint32(id)
		if item.value > unique[pid].value {
			unique[pid] = item
		}
	}
	out := make([]memoryCounter, 0, len(unique))
	for _, item := range unique {
		out = append(out, item)
	}
	return out
}

type vramResult struct {
	rows           []appMemory
	source, reason string
	filtered       bool
}

func selectVRAM(direct, local, dedicated []memoryCounter, luid uint64, pids map[uint32]string, titles map[string]string, capacity, used int64) vramResult {
	var result vramResult
	for i, source := range []string{"Direct", "Local estimate", "Dedicated estimate"} {
		items := [][]memoryCounter{direct, local, dedicated}[i]
		if i != 0 {
			items = onAdapter(items, luid)
		}
		if len(items) == 0 {
			continue
		}
		rows, hidden := plausibleVRAM(items, pids, titles, capacity, used)
		result.filtered = result.filtered || hidden
		if len(rows) > 0 {
			result.rows = rows
			result.source = source
			return result
		}
		result.reason = "Windows reported GPU processes without matching running apps."
	}
	if result.filtered {
		result.reason = "No app readings passed the GPU memory checks."
	} else if result.reason == "" {
		if len(local)+len(dedicated) > 0 {
			result.reason = "No Windows process counters matched the dashboard GPU."
		} else {
			result.reason = "Windows returned no per-app GPU samples. Try again with a game open."
		}
	}
	return result
}
