package main

import (
	"bytes"
	"golang.org/x/sys/windows"
	"image/png"
	"path/filepath"
	"testing"
)

func TestLiveAppRAM(t *testing.T) {
	data := appUsage()
	rows, _ := data["ram"].([]appMemory)
	if len(rows) == 0 || len(rows) > 8 {
		t.Fatalf("Expected private working sets, got %d", len(rows))
	}
	for i, r := range rows {
		if r.Bytes <= 0 || r.Name == "" || (i > 0 && r.Bytes > rows[i-1].Bytes) {
			t.Fatal("invalid ranking")
		}
	}
}

func TestAppIconRendering(t *testing.T) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	raw := iconPNG(filepath.Join(dir, "cmd.exe"))
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Fatal("invalid process icon", err)
	}
}
