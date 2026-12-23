package main

import "testing"

func TestVRAMSources(t *testing.T) {
	const mb = 1 << 20
	const luid = uint64(0x100001234)
	names := map[uint32]string{1: "Voicemod.exe", 2: "NVIDIA Overlay.exe", 3: "DiscordPTB.exe", 4: "chrome.exe"}
	fallback := []memoryCounter{
		{"pid_1_luid_0x00000001_0x00001234_phys_0", 24258 * mb},
		{"pid_2_luid_0x00000001_0x00001234_phys_0", 14428 * mb},
		{"pid_3_luid_0x00000001_0x00001234_phys_0", 220 * mb},
		{"pid_3_luid_0x00000001_0x00001234_phys_0#1", 220 * mb},
		{"pid_4_luid_0x00000000_0x00001234_phys_0", 200 * mb},
	}
	check := func(d, l []memoryCounter, src string, n int64) {
		t.Helper()
		v := selectVRAM(d, l, fallback, luid, names, nil, 16384*mb, 4800*mb)
		if v.source != src || len(v.rows) != 1 || v.rows[0].Bytes != n*mb {
			t.Fatal(v)
		}
	}
	check(nil, nil, "Dedicated estimate", 220)
	local := []memoryCounter{{"pid_4_luid_0x1_0x1234_phys_0", 290 * mb}}
	check(nil, local, "Local estimate", 290)
	check([]memoryCounter{{"pid_4_", 110 * mb}}, local, "Direct", 110)
	check([]memoryCounter{{"pid_4_", 20000 * mb}}, local, "Local estimate", 290)
	if got := selectVRAM(nil, nil, fallback, 0x7654, names, nil, 16384*mb, 4800*mb); got.reason == "" || len(got.rows) != 0 {
		t.Fatal(got)
	}
}

func TestHardwareMatch(t *testing.T) {
	g := gpu("NVIDIA GeForce RTX 5080, 42, 55, 100, 2450, 4800, 16384, 00000000:0A:00.0")
	addr := g["pci"].(string)
	devices := []gpuIdentity{{1, 0x1002, pciAddress{2, 0, 0}}, {0x100001234, 0x10de, pciAddress{10, 0, 0}}}
	if g["total"] != float64(16384) || pciMatch(addr, devices) != 0x100001234 {
		t.Fatal(g)
	}
	for _, s := range []string{"", "N/A", "0000:00:00.0", "0000:02:00.0", "0001:0a:00.0", "0000:0a:00.1", "0000:0a:20.0"} {
		if pciMatch(s, devices) != 0 {
			t.Fatal(s)
		}
	}
	if pciMatch(addr, append(devices, gpuIdentity{4, 0x10de, pciAddress{10, 0, 0}})) != 0 {
		t.Fatal("ambiguous adapter")
	}
	rows := []memoryCounter{{"pid_1_luid_0x0_0x1_phys_0", 500 << 20}, {"pid_2_luid_0x1_0x1234_phys_0", 200 << 20}}
	v := selectVRAM(nil, nil, rows, pciMatch(addr, devices), map[uint32]string{1: "chrome.exe", 2: "Discord.exe"}, nil, 16384<<20, 4800<<20)
	if len(v.rows) != 1 || v.rows[0].Bytes != 200<<20 {
		t.Fatal(v)
	}
}
