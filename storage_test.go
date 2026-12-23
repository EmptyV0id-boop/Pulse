package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageMap(t *testing.T) {
	root := t.TempDir()
	for name, size := range map[string]int{"Videos/recording.MKV": 100, "Windows/Logs/test.txt": 12, "Program Files (x86)/Steam/steamapps/common/demo/app.exe": 40, "Docs/paper.pdf": 20, "Videos/sub/file.mp4": 3, "only.zip": 10, "Ignore/big.txt": 250} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var got storageReport
	cb := func(r storageReport) { got = r }
	skip := func(f os.FileInfo) bool { return f.Name() == "Ignore" }
	scanStorage(context.Background(), root, skip, cb)
	if got.Running || got.Count != 6 || got.Bytes != 185 || got.Categories["Video"] != 103 || got.Categories["Games"] != 40 || got.Folders["Root"][0].Size != 103 || got.Folders["All"][0].Size != 100 || got.Skipped != 1 {
		t.Fatal(got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	scanStorage(ctx, root, skip, cb)
	if got.Running || !got.Canceled || got.Bytes != 0 {
		t.Fatal(got)
	}
}
func TestVRAMSanity(t *testing.T) {
	const mb = 1 << 20
	input := []memoryCounter{{"pid_1_luid", 24258 * mb}, {"pid_2_luid", 14428 * mb}, {"pid_3_luid", 650 * mb}, {"pid_4_luid", 90 * mb}}
	pids := map[uint32]string{1: "voicemod.exe", 2: "NVIDIA Overlay.exe", 3: "DiscordPTB.exe", 4: "DiscordPTB.exe"}
	rows, filtered := plausibleVRAM(input, pids, nil, 16384*mb, 5000*mb)
	if !filtered || len(rows) != 1 || rows[0].Bytes != 740*mb || !strings.Contains(rows[0].Name, "Discord") {
		t.Fatal(rows)
	}
}
