package main

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The built-in profiles supply friendly labels. Unlisted games keep the
// executable basename so distinct titles aren't merged by a title heuristic.
var ignored = strings.Fields(strings.ToLower(`
dwm.exe explorer.exe applicationframehost.exe systemsettings.exe textinputhost.exe
shellexperiencehost.exe startmenuexperiencehost.exe searchhost.exe taskmgr.exe
lockapp.exe windowsTerminal.exe powershell.exe cmd.exe conhost.exe widgets.exe
chrome.exe msedge.exe msedgewebview2.exe firefox.exe brave.exe opera.exe
opera_gx.exe vivaldi.exe arc.exe browser.exe waterfox.exe zen.exe
discord.exe discordptb.exe discordcanary.exe steam.exe steamwebhelper.exe
gameoverlayui.exe epicgameslauncher.exe epicwebhelper.exe battle.net.exe
eaapp.exe eadesktop.exe ubisoftconnect.exe upc.exe riotclientux.exe
riotclientuxrender.exe xboxpcapp.exe gamebar.exe gamebarftserver.exe
obs64.exe obs32.exe streamlabs.exe slobs.exe spotify.exe teams.exe
ms-teams.exe nvcontainer.exe nvidiaapp.exe nvsphelper64.exe pulse.exe
pulsesensors.exe presentmon.exe vlc.exe
`))

func allowedExe(name string) bool {
	if len(name) <= 4 || len(name) > 255 || !utf8.ValidString(name) || !strings.HasSuffix(strings.ToLower(name), ".exe") || strings.ContainsAny(name, "\\/:*?\"<>|") {
		return false
	}
	for _, c := range name {
		if unicode.IsControl(c) || unicode.In(c, unicode.Cf) {
			return false
		}
	}
	lower := strings.ToLower(name)
	switch lower {
	case "streamlabs desktop.exe", "streamlabs obs.exe", "nvidia overlay.exe", "nvidia share.exe", "nvidia app.exe":
		return false
	}
	for _, skip := range ignored {
		if lower == skip {
			return false
		}
	}
	return true
}
func validProfile(name string) bool {
	for _, label := range games {
		if name == label {
			return true
		}
	}
	return allowedExe(name)
}

// Selection state and the stream table are protected by lock.
var foreground string
var pinned string

func updateForeground(pid uint32) {
	lock.Lock()
	defer lock.Unlock()
	foreground = strconv.FormatUint(uint64(pid), 10)
}
func setPinned(name string) {
	lock.Lock()
	defer lock.Unlock()
	pinned = ""
	if validProfile(name) {
		pinned = name
	}
}

func admit(exe, pid string) string {
	if label := games[strings.ToLower(exe)]; label != "" {
		return label
	}
	if pid == "" || pid == "0" || !allowedExe(exe) {
		return ""
	}
	if strings.EqualFold(exe, pinned) {
		return pinned
	}
	if pid == followed.id && strings.EqualFold(exe, followed.name) {
		return followed.name
	}
	if pid == foreground {
		return exe
	}
	return ""
}

func (s *stream) ready() bool {
	if !s.discovered || strings.EqualFold(s.name, pinned) || (s.pid == followed.id && strings.EqualFold(s.name, followed.name)) {
		return true
	}
	a := s.frames
	// A short burst from opening a desktop window shouldn't take over Auto.
	if len(a) >= 6 && a[len(a)-1].t.Sub(a[0].t) >= 200*time.Millisecond {
		s.discovered = false
		return true
	}
	return false
}

// Retain only the last Auto target, including across swap-chain changes.
// Its identity is internal and is stripped before publishing dashboard data.
type gameTarget struct{ name, id string }

var followed gameTarget

func (t gameTarget) pid() uint32 {
	n, _ := strconv.ParseUint(t.id, 10, 32)
	return uint32(n)
}

func followGames(m M, front uint32, alive func(gameTarget) bool) gameTarget {
	rows := m["games"].(M)
	frontID := strconv.FormatUint(uint64(front), 10)
	lock.Lock()
	auto, choice := followed, pinned
	lock.Unlock()
	var focused, best gameTarget
	var highest float64
	for name, raw := range rows {
		r := raw.(M)
		id, _ := r["pid"].(string)
		if id == "" || id == "0" {
			continue
		}
		r["background"] = id != frontID
		t := gameTarget{name, id}
		if id == frontID {
			focused = t
		}
		if fps, _ := r["fps"].(float64); fps > highest {
			highest = fps
			best = t
		}
	}
	if focused.name != "" {
		auto = focused
	} else if auto.name != "" {
		row, _ := rows[auto.name].(M)
		if row["pid"] != auto.id {
			if alive(auto) {
				// Keep selection without inventing or replaying a frame.
				rows[auto.name] = M{"pid": auto.id, "background": auto.id != frontID, "waiting": true}
			} else {
				auto = gameTarget{}
			}
		}
	}
	if auto.name == "" {
		auto = best
	}
	lock.Lock()
	followed = auto
	lock.Unlock()
	m["focused"] = auto.name
	if choice != "" {
		row, _ := rows[choice].(M)
		id, _ := row["pid"].(string)
		return gameTarget{choice, id}
	}
	return auto
}
