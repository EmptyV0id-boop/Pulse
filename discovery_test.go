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

func TestFollowAcrossAltTab(t *testing.T) {
	old, prev := streams, followed
	defer func() { streams = old; followed = prev; updateForeground(0); setPinned("") }()
	streams = map[string]*stream{}
	followed = gameTarget{}
	base := time.Now()
	b := sessionBook{}
	step := func(second int, front uint32, alive bool) (gameTarget, M) {
		now := base.Add(time.Duration(second) * time.Second)
		updateForeground(front)
		m := frames(now)
		target := followGames(m, front, func(gameTarget) bool { return alive })
		b.tick(now, target.pid(), target.name, m)
		return target, mobileData(m, pinned)
	}
	streams["a"] = &stream{name: "Demo.exe", pid: "42", frames: []frame{{base, 5}}}
	streams["b"] = &stream{name: "Demo.exe", pid: "43", frames: []frame{{base, 2}, {base, 2}}}
	if g, m := step(0, 42, true); g.id != "42" || m["background"] != false {
		t.Fatal(g, m)
	}
	streams["a"].frames = append(streams["a"].frames, frame{base.Add(time.Second), 15})
	if g, m := step(1, 99, true); g.id != "42" || m["background"] != true || m["fps"] != 100.0 || len(b.list) != 1 || b.list[0].Count != 2 {
		t.Fatal(g, m, b.list)
	}
	streams["other"] = &stream{name: "Geometry Dash", pid: "12", frames: []frame{{base.Add(8 * time.Second), 2}}}
	if g, m := step(8, 99, true); g.id != "42" || m["fps"] != nil || m["waiting"] != true || b.active != 0 {
		t.Fatal(g, m)
	}
	if admit("Demo.exe", "42") == "" || admit("Demo.exe", "43") != "" {
		t.Fatal("wrong process re-admitted")
	}
	streams["new"] = &stream{name: "Demo.exe", pid: "42", discovered: true, frames: []frame{{base.Add(9 * time.Second), 10}}}
	if g, m := step(9, 99, true); g.id != "42" || m["fps"] != 100.0 || b.list[0].Count != 3 {
		t.Fatal(g, m)
	}
	setPinned("Geometry Dash")
	if g, m := step(9, 42, true); g.id != "12" || m["background"] != true {
		t.Fatal("locked game", g, m)
	}
	setPinned("Auto")
	if g, m := step(9, 12, true); g.id != "12" || m["background"] != false {
		t.Fatal("switch", g, m)
	}
	if g, m := step(17, 99, false); g.id != "" || m["waiting"] != nil {
		t.Fatal("exit", g, m)
	}
}
