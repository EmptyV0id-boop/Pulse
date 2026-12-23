package main

import "testing"

func TestMemoryGroups(t *testing.T) {
	rows := rankMemory([]memoryCounter{{"chrome#9", 21}, {"Chrome", 14}, {"steamwebhelper", 10}, {"steam", 7}, {"_Total", 999}, {"BALDI", 29}, {"Idle", 80}}, nil, map[string]string{"baldi.exe": "Baldi's Basics"})
	if len(rows) != 3 || rows[0] != (appMemory{"Google Chrome", 35, 2}) || rows[1].Name != "Baldi's Basics" || rows[2] != (appMemory{"Steam", 17, 2}) {
		t.Fatal(rows)
	}
	rows = rankMemory([]memoryCounter{{"pid_23_luid_0_phys_0", 8}, {"pid_23_luid_1_phys_0", 5}, {"pid_41_luid_0_phys_0", 2}, {"pid_777_luid_1_phys_0", 50}}, map[uint32]string{23: "Streamlabs Desktop.exe", 41: "slobs.exe"}, nil)
	if len(rows) != 1 || rows[0] != (appMemory{"Streamlabs Desktop", 15, 2}) {
		t.Fatal(rows)
	}
	for key, want := range map[string]string{"Bodycam-Win64-Shipping#1": "Bodycam", "ExampleGame-Win64-Shipping.exe": "Example Game", "DiscordPTB.exe": "Discord PTB", "GeometryDash": "Geometry Dash", "msedge#10": "Microsoft Edge"} {
		if got := appName(key, nil); got != want {
			t.Errorf("%s: %s", key, got)
		}
	}
}
