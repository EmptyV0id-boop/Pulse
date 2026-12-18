package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartMenuLink(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Games & tools", "Moved folder"} {
		folder := filepath.Join(dir, name)
		if err := os.Mkdir(folder, 0700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(folder, "Pulse.exe")
		if err := os.WriteFile(target, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := writeShortcut(target, dir); err != nil {
			t.Fatal(err)
		}
		link, err := os.Stat(filepath.Join(dir, "Pulse.lnk"))
		if err != nil || link.Size() < 76 {
			t.Fatal("missing Windows shortcut", err)
		}
	}
}
