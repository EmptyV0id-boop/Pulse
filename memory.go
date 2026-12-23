package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type appMemory struct {
	Name      string
	Bytes     int64
	Processes int
}

var appLabels = map[string]string{
	"chrome": "Google Chrome", "msedge": "Microsoft Edge", "msedgewebview2": "Edge WebView2", "firefox": "Firefox", "brave": "Brave", "opera": "Opera", "arc": "Arc",
	"discord": "Discord", "discordptb": "Discord PTB", "discordcanary": "Discord Canary", "discordhookhelper64": "Discord",
	"steam": "Steam", "steamwebhelper": "Steam", "steamservice": "Steam", "gameoverlayui": "Steam",
	"epicgameslauncher": "Epic Games Launcher", "epicwebhelper": "Epic Games Launcher",
	"streamlabs desktop": "Streamlabs Desktop", "streamlabs obs": "Streamlabs Desktop", "streamlabs": "Streamlabs Desktop", "slobs": "Streamlabs Desktop", "obs64": "OBS Studio", "obs-browser-page": "OBS Studio",
	"minecraftlauncher": "Minecraft Launcher", "javaw": "Java", "java": "Java", "robloxplayerbeta": "Roblox",
	"nvcontainer": "NVIDIA Container", "nvsphelper64": "NVIDIA Overlay", "nvidia share": "NVIDIA Overlay", "nvidia overlay": "NVIDIA Overlay", "nvidia app": "NVIDIA App",
	"svchost": "Windows Services", "explorer": "File Explorer", "dwm": "Desktop Window Manager", "msmpeng": "Microsoft Defender", "securityhealthservice": "Windows Security", "searchhost": "Windows Search", "searchindexer": "Windows Search", "startmenuexperiencehost": "Start Menu", "shellexperiencehost": "Windows Shell", "taskmgr": "Task Manager", "system": "Windows System", "memory compression": "Memory Compression", "runtimebroker": "Runtime Broker", "textinputhost": "Windows Input", "applicationframehost": "Windows Apps",
	"pulse": "Pulse", "pulsecpusensors": "Pulse", "pulsesensors": "Pulse", "presentmon": "PresentMon",
	"code": "Visual Studio Code", "photoshop": "Adobe Photoshop", "spotify": "Spotify", "chatgpt": "ChatGPT", "streamdeck": "Stream Deck", "lghub": "Logitech G HUB", "lghub_agent": "Logitech G HUB", "lghub_system_tray": "Logitech G HUB",
}
var instanceSuffix = regexp.MustCompile(`#[0-9]+$`)
var wordBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)
var gpuPID = regexp.MustCompile(`(?i)^pid_([0-9]+)_`)

func appName(raw string, labels map[string]string) string {
	base := instanceSuffix.ReplaceAllString(strings.TrimSpace(raw), "")
	if strings.HasSuffix(strings.ToLower(base), ".exe") {
		base = base[:len(base)-4]
	}
	key := strings.ToLower(base)
	if key == "" || key == "_total" || key == "idle" {
		return ""
	}
	if name := labels[key+".exe"]; name != "" {
		return name
	}
	if name := appLabels[key]; name != "" {
		return name
	}
	if name := games[key+".exe"]; name != "" {
		return name
	}
	base = buildSuffix.ReplaceAllString(base, "")
	base = wordBoundary.ReplaceAllString(base, "$1 $2")
	base = strings.NewReplacer("_", " ", "-", " ", ".", " ").Replace(base)
	words := strings.Fields(base)
	for i, w := range words {
		chars := []rune(w)
		chars[0] = unicode.ToUpper(chars[0])
		words[i] = string(chars)
	}
	return cleanTitle(strings.Join(words, " "))
}

type memoryCounter struct {
	name  string
	value int64
}

func allMemory(items []memoryCounter, pids map[uint32]string, labels map[string]string) []appMemory {
	groups := map[string]*appMemory{}
	seen := map[uint32]bool{}
	for _, item := range items {
		if item.value <= 0 {
			continue
		}
		raw := item.name
		count := true
		if pids != nil {
			fields := gpuPID.FindStringSubmatch(raw)
			if fields == nil {
				continue
			}
			id, err := strconv.ParseUint(fields[1], 10, 32)
			if err != nil {
				continue
			}
			pid := uint32(id)
			raw = pids[pid]
			count = !seen[pid]
			seen[pid] = true
		}
		name := appName(raw, labels)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		g := groups[key]
		if g == nil {
			g = &appMemory{Name: name}
			groups[key] = g
		}
		g.Bytes += item.value
		if count {
			g.Processes++
		}
	}
	rows := make([]appMemory, 0, len(groups))
	for _, g := range groups {
		rows = append(rows, *g)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Bytes == rows[j].Bytes {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Bytes > rows[j].Bytes
	})
	return rows
}
func rankMemory(items []memoryCounter, pids map[uint32]string, labels map[string]string) []appMemory {
	rows := allMemory(items, pids, labels)
	if len(rows) > 8 {
		rows = rows[:8]
	}
	return rows
}

// Remove impossible groups before taking the top eight. Never rescale
// or clamp a bad value to look like an actual reading.
func plausibleVRAM(items []memoryCounter, pids map[uint32]string, titles map[string]string, capacity, used int64) ([]appMemory, bool) {
	if capacity <= 0 || used <= 0 || used > capacity {
		return nil, true
	}
	rows := allMemory(items, pids, titles)
	clean := rows[:0]
	hidden := false
	for _, r := range rows {
		if r.Bytes > used || r.Bytes > capacity || r.Bytes <= 0 {
			hidden = true
			continue
		}
		if len(clean) < 8 {
			clean = append(clean, r)
		}
	}
	return clean, hidden
}
