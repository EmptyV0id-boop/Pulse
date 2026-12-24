package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

const startupKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const startupName = "PulseGamingDashboard"
const backgroundKey = `Software\PulseGamingDashboard`

type desktopOptions struct {
	mu                             sync.Mutex
	tray                           *pulseTray
	background                     bool
	program, settingsKey, loginKey string
}

func loadDesktop(t *pulseTray) *desktopOptions {
	path, _ := os.Executable()
	d := &desktopOptions{tray: t, program: path, settingsKey: backgroundKey, loginKey: startupKey}
	if key, e := registry.OpenKey(registry.CURRENT_USER, d.settingsKey, registry.QUERY_VALUE); e == nil {
		v, _, _ := key.GetIntegerValue("RunInBackground")
		d.background = v == 1
		key.Close()
	}
	return d
}
func (d *desktopOptions) loginCommand() string { return `"` + d.program + `" --startup` }
func (d *desktopOptions) startup() bool {
	key, e := registry.OpenKey(registry.CURRENT_USER, d.loginKey, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer key.Close()
	cmd, _, e := key.GetStringValue(startupName)
	return e == nil && strings.EqualFold(cmd, d.loginCommand())
}
func (d *desktopOptions) setStartup(on bool) error {
	if d.program == "" || len([]rune(d.loginCommand())) > 259 {
		return errors.New("The Pulse path is too long for Windows startup.")
	}
	key, _, e := registry.CreateKey(registry.CURRENT_USER, d.loginKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer key.Close()
	cmd, _, e := key.GetStringValue(startupName)
	if e != nil && !errors.Is(e, registry.ErrNotExist) {
		return e
	}
	if e == nil && !strings.EqualFold(cmd, d.loginCommand()) {
		return errors.New("Another copy of Pulse owns the startup entry. Turn off startup in that copy first.")
	}
	if on {
		return key.SetStringValue(startupName, d.loginCommand())
	}
	if e == nil {
		return key.DeleteValue(startupName)
	}
	return nil
}
func (d *desktopOptions) setBackground(on bool) error {
	if on && !d.tray.show(true) {
		return errors.New("Windows could not show the tray icon. Try again after Explorer starts.")
	}
	key, _, e := registry.CreateKey(registry.CURRENT_USER, d.settingsKey, registry.SET_VALUE)
	if e == nil {
		defer key.Close()
		var val uint32
		if on {
			val = 1
		}
		e = key.SetDWordValue("RunInBackground", val)
	}
	if e != nil {
		d.tray.show(d.background)
		return e
	}
	d.background = on
	d.tray.show(on)
	return nil
}
func (d *desktopOptions) endpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	switch r.URL.Query().Get("action") {
	case "status":
	case "tray-on":
		err = d.setBackground(true)
	case "tray-off":
		err = d.setBackground(false)
	case "startup-on":
		err = d.setStartup(true)
	case "startup-off":
		err = d.setStartup(false)
	default:
		http.NotFound(w, r)
		return
	}
	status := M{"background": d.background, "startup": d.startup(), "icon": d.tray.installed.Load()}
	if err != nil {
		status["error"] = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
func (d *desktopOptions) keepAlive() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.background && d.tray.show(true)
}
func (d *desktopOptions) silentStartup(arg string) bool {
	if arg != "--startup" || !d.background {
		return false
	}
	// Explorer may still be initializing its notification area at sign-in.
	for i := 0; i < 10; i++ {
		if d.keepAlive() {
			return true
		}
		time.Sleep(time.Second)
	}
	return false
}
func restorePinned() {
	root, e := os.UserConfigDir()
	if e != nil {
		return
	}
	var p prefs
	if b, e := os.ReadFile(filepath.Join(root, "Pulse", "settings.json")); e == nil && json.Unmarshal(b, &p) == nil && p.valid() {
		setPinned(p.Game)
	}
}
