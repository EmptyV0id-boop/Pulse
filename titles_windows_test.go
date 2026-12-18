package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestWindowsProductTitle(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if title := lookupTitle(filepath.Base(exe), strconv.Itoa(os.Getpid())); title != "Pulse" {
		t.Fatalf("embedded product name = %q", title)
	}
}
