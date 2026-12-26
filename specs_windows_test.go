package main

import (
	"os"
	"testing"
)

func TestRunnerCIM(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("Windows CI integration")
	}
	s := readInventory()
	if s == nil || s.CPU == "" || s.Cores <= 0 || s.Threads <= 0 {
		t.Fatal("Windows CPU inventory missing")
	}
	if len(s.Drives) == 0 || s.Drives[0].Bytes == 0 {
		t.Fatal("Windows disk inventory missing")
	}
}
