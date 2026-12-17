package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	capture(strings.NewReader("Application,ProcessID,SwapChainAddress,MsBetweenPresents\r\n" + strings.Repeat("GeometryDash.exe,1,2,2.00\r\n", 999) + "GeometryDash.exe,1,2,12\r\nGeometryDash.exe,1,3,50\r\njavaw.exe,2,3,4\r\nbrowser.exe,4,4,30\r\n"))
	o := frames(time.Now())["games"].(M)
	g := o["Geometry Dash"].(M)
	if len(o) != 2 || g["1000"] != float64(1000)/12 || g["100"] != float64(1000)/3 || g["fps"] != float64(1000000)/2010 {
		t.Fatal(o)
	}
	if len(frames(time.Now().Add(10 * time.Second))["games"].(M)) != 0 {
		t.Fatal("stale data")
	}
}
func TestGPU(t *testing.T) {
	m := gpu("NVIDIA GeForce RTX 5080, 65, 60, [N/A], 2800, 4096, 16384")
	if m["watts"] != nil || m["load"] != 65.0 || m["vram"] != 4096.0 || m["total"] != 16384.0 {
		t.Fatal(m)
	}
	if len(gpu("No devices were found")) > 0 {
		t.Fatal("unexpected reading")
	}
}
func TestSensors(t *testing.T) {
	var root Node
	json.Unmarshal([]byte(`{"Children":[{"SensorId":"/amdcpu/0/temperature/0","Text":"Core (Tctl/Tdie)","Value":"56,5 °C"},{"SensorId":"/amdcpu/0/power/0","Text":"CPU Package","Value":"43.7 W"}]}`), &root)
	m := M{}
	sensors(root, m)
	if m["ct"] != 56.5 || m["cw"] != 43.7 {
		t.Fatal(m)
	}
}

func TestPresentMon231(t *testing.T) {
	streams = map[string]*stream{}
	capture(strings.NewReader("\ufeffApplication,ProcessID,SwapChainAddress,Runtime,SyncInterval,PresentFlags,Dropped,TimeInSeconds,msInPresentAPI,msBetweenPresents,AllowsTearing\r\nGeometryDash.exe,321,0xA,Other,0,0,0,2.30,0.101,2.08333333333333,0\r\n"))
	games := frames(time.Now())["games"].(M)
	gd, ok := games["Geometry Dash"].(M)
	if !ok || gd["fps"].(float64) < 479.99 || gd["fps"].(float64) > 480.01 {
		t.Fatal(games)
	}
	streams = map[string]*stream{}
}
func TestDiagnostics(t *testing.T) {
	var d diagnosticTail
	d.Write([]byte("warning: PresentMon requires elevated privilege\r\nerror: failed to start trace session: access denied.\r\n"))
	if !strings.Contains(exitMessage(6, d.text), "Access denied") {
		t.Fatal(d.text)
	}
	if !strings.Contains(exitMessage(1, "error: unrecognized argument --abc"), "--abc") {
		t.Fatal("lost error")
	}
	if strings.Contains(exitMessage(0, "warning: elevated privilege"), "Access denied") {
		t.Fatal("misclassified warning")
	}
}
func TestRobloxFocus(t *testing.T) {
	streams = map[string]*stream{}
	capture(strings.NewReader("Application,ProcessID,SwapChainAddress,msBetweenPresents\r\nGeometryDash.exe,8,A,2.083333\r\nRobloxPlayerBeta.exe,12,B,16.666667\r\n"))
	now := time.Now()
	data := frames(now)["games"].(M)
	if len(data) != 2 || data["Roblox"] == nil || focusedGame(12, now) != "Roblox" || focusedGame(8, now) != "Geometry Dash" || focusedGame(77, now) != "" || focusedGame(12, now.Add(time.Second*3)) != "" {
		t.Fatal(data)
	}
	streams = map[string]*stream{}
}

func TestBodycamSteam(t *testing.T) {
	old := streams
	defer func() { streams = old }()
	for _, exe := range []string{`D:\SteamLibrary\steamapps\common\Bodycam\Bodycam\Binaries\Win64\Bodycam-Win64-Shipping.exe`, "BODYCAM.EXE"} {
		streams = map[string]*stream{}
		capture(strings.NewReader("Application,ProcessID,SwapChainAddress,msBetweenPresents\r\nGeometryDash.exe,8,A,2.083333\r\n" + exe + ",19,B,10\r\nBodycamLauncher.exe,12,C,1\r\n"))
		now := time.Now()
		data := frames(now)["games"].(M)
		game, ok := data["Bodycam"].(M)
		if !ok || game["fps"] != 100.0 || len(data) != 2 || focusedGame(19, now) != "Bodycam" || focusedGame(12, now) != "" || focusedGame(8, now) != "Geometry Dash" {
			t.Fatal(data)
		}
	}
}
