package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSteamGameTitle(t *testing.T) {
	root := filepath.Join(t.TempDir(), "steamapps")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{
		"appmanifest_1.acf": `"name" "Unrelated"
 "installdir" "Other"`,
		"appmanifest_2.acf": `"AppState"
 {
   "name"  "Baldi's Basics Classic Remastered"
   "installdir" "Baldi"
 }`,
	} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if title := steamTitle(filepath.Join(root, "common", "BALDI", "Binaries", "Win64", "BALDI.exe")); title != "Baldi's Basics Classic Remastered" {
		t.Fatal(title)
	}
	if title := steamTitle(filepath.Join(root, "common", "Unknown", "BALDI.exe")); title != "" {
		t.Fatal(title)
	}
}
func TestCleanNames(t *testing.T) {
	for key, want := range map[string]string{"BALDI.exe": "Baldi", "One_Game-Win64-Shipping.EXE": "One Game", "Geometry Dash": "Geometry Dash", "Portal 2.exe": "Portal 2"} {
		if got := fallbackTitle(key); got != want {
			t.Fatal(got)
		}
	}
	for _, bad := range []string{"Unity Player", "C:\\private\\game.exe", "Test.EXE", "Unreal Engine"} {
		if cleanTitle(bad) != "" {
			t.Fatal(bad)
		}
	}
}
