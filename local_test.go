package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLocalRyzen(t *testing.T) {
	header := ",/amdcpu/0/temperature/1,/amdcpu/0/power/0,/amdcpu/0/temperature/2,/gpu-nvidia/0/temperature/0\r\nTime,\"Core (Tctl/Tdie)\",\"Package\",\"CCD1 (Tdie)\",\"GPU Core\"\r\n"
	rows := strings.Repeat("12/17/2026 10:32:42,47,18,49,35\r\n", 12000)
	s := header + rows + "12/17/2026 10:32:44,57.5,42.8,61,37\r\n12/17/2026 10:32:46,5"
	m := logSample(strings.NewReader(s), int64(len(s)))
	if m["ct"] != 57.5 || m["cw"] != 42.8 {
		t.Fatal(m)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "LibreHardwareMonitorLog-2026-12-17-1.csv")
	if e := os.WriteFile(path, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	if recentLog([]string{dir}, now)["ct"] != 57.5 || recentLog([]string{dir}, now.Add(time.Minute)) != nil {
		t.Fatal("freshness")
	}
}
