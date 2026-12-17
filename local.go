package main

import (
	"bytes"
	"encoding/csv"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Read the two header rows and the last complete sample, independent of log length.
func logSample(f io.ReaderAt, size int64) M {
	const limit int64 = 256 << 10
	r := csv.NewReader(io.NewSectionReader(f, 0, min(limit, size)))
	r.FieldsPerRecord = -1
	ids, e := r.Read()
	if e != nil {
		return nil
	}
	labels, e := r.Read()
	if e != nil || len(labels) != len(ids) {
		return nil
	}
	start := max(int64(0), size-limit)
	buf, e := io.ReadAll(io.NewSectionReader(f, start, size-start))
	if e != nil {
		return nil
	}
	end := bytes.LastIndexByte(buf, '\n')
	if end < 1 {
		return nil
	}
	begin := bytes.LastIndexByte(buf[:end], '\n') + 1
	if begin == 0 {
		return nil
	}
	vals, e := csv.NewReader(bytes.NewReader(buf[begin:end])).Read()
	if e != nil || len(vals) != len(ids) {
		return nil
	}
	out := M{}
	best := 0
	for i, id := range ids {
		id = strings.ToLower(id)
		if !strings.Contains(id, "cpu/") {
			continue
		}
		v, e := strconv.ParseFloat(strings.TrimSpace(vals[i]), 64)
		if e != nil || math.IsInf(v, 0) || math.IsNaN(v) {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(labels[i]))
		if strings.Contains(id, "/power/") && strings.Contains(name, "package") {
			out["cw"] = v
		}
		if strings.Contains(id, "/temperature/") {
			rank := tempPriority(name)
			if rank > best {
				best = rank
				out["ct"] = v
			}
		}
	}
	return out
}

func tempPriority(name string) int {
	switch {
	case strings.Contains(name, "ccd"):
		return 0
	case strings.Contains(name, "tctl/tdie"):
		return 4
	case strings.Contains(name, "tdie"):
		return 3
	case strings.Contains(name, "package"):
		return 2
	case strings.Contains(name, "tctl"):
		return 1
	}
	return 0
}

func recentLog(dirs []string, now time.Time) M {
	var newest time.Time
	var path string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			name := strings.ToLower(entry.Name())
			if !strings.HasPrefix(name, "librehardwaremonitorlog-") || !strings.HasSuffix(name, ".csv") || !entry.Type().IsRegular() {
				continue
			}
			info, e := entry.Info()
			if e != nil {
				continue
			}
			t := info.ModTime()
			if t.After(newest) && now.Sub(t) < 12*time.Second && now.Sub(t) > -2*time.Second {
				path = filepath.Join(dir, entry.Name())
				newest = t
			}
		}
	}
	if path == "" {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil || !fi.Mode().IsRegular() {
		return nil
	}
	return logSample(f, fi.Size())
}
