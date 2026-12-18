package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestUniversal(t *testing.T) {
	old := streams
	defer func() { streams = old; setPinned(""); updateForeground(0) }()
	streams = map[string]*stream{}
	const header = "Application,ProcessID,SwapChainAddress,msBetweenPresents\n"
	feed := func(name string, id int) {
		capture(strings.NewReader(header + strings.Repeat(fmt.Sprintf("%s,%d,1,10\n", name, id), 8)))
	}
	feed("GeometryDash.exe", 9)
	feed("Unlisted.exe", 77)
	if len(streams) != 1 {
		t.Fatal("background app admitted")
	}
	updateForeground(12)
	feed("msedge.exe", 12)
	feed("Streamlabs Desktop.exe", 12)
	if len(streams) != 1 {
		t.Fatal("desktop app admitted")
	}
	updateForeground(77)
	feed(`C:\Games\Sample Game\Sample-Win64-Shipping.exe`, 77)
	now := time.Now()
	if focusedGame(77, now) != "" {
		t.Fatal("short burst took focus")
	}
	for _, s := range streams {
		if s.pid == "77" {
			s.frames[0].t = now.Add(-time.Second)
		}
	}
	got := frames(now)["games"].(M)
	if len(got) != 2 || focusedGame(77, now) != "Sample-Win64-Shipping.exe" {
		t.Fatal(got)
	}
	updateForeground(9)
	feed("Sample-Win64-Shipping.exe", 77)
	if focusedGame(9, time.Now()) != "Geometry Dash" {
		t.Fatal("return to known game")
	}
	frames(now.Add(time.Minute * 2))
	setPinned("Unlisted.exe")
	feed("Unlisted.exe", 77)
	if frames(time.Now())["games"].(M)["Unlisted.exe"] == nil {
		t.Fatal("no pinned capture")
	}
}
func TestProfileValidation(t *testing.T) {
	for _, s := range []string{"Other.Game.exe", "未登録.EXE", "Geometry Dash"} {
		if !validProfile(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "Auto", "unknown", "<unknown>.exe", "a/b.exe", "steamwebhelper.exe", "discord.exe"} {
		if validProfile(s) {
			t.Fatal(s)
		}
	}
}
