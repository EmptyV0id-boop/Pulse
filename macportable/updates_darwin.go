package main

import (
	"encoding/json"
	"github.com/ebitengine/purego"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type updateState struct {
	Message, Tag         string
	Busy, Ready, Restart bool
}

var events = make(chan updateState, 1)
var active bool
var available offer

func reportUpdate(s updateState) {
	b, _ := json.Marshal(s)
	evaluate("updateStatus(" + string(b) + ")")
}
func pollUpdates() {
	select {
	case s := <-events:
		active = false
		reportUpdate(s)
		if s.Restart {
			send(app, "terminate:", id(0))
		}
	default:
	}
}
func checkForUpdates() {
	if active {
		return
	}
	active = true
	reportUpdate(updateState{Busy: true, Message: "Checking GitHub…"})
	go func() {
		o, e := lookup(current)
		if e != nil {
			events <- updateState{Message: "Couldn’t check Mac releases. Try again later."}
			return
		}
		available = o
		if o.Tag == current {
			events <- updateState{Message: "You’re up to date."}
			return
		}
		events <- updateState{Message: "Available · " + strings.TrimPrefix(o.Tag, "mac-v"), Ready: true, Tag: o.Tag}
	}()
}
func installUpdate() {
	if active || available.File.Size == 0 {
		return
	}
	active = true
	alert := makeObj("NSAlert")
	defer send(alert, "release")
	send(alert, "setMessageText:", str("Install Pulse "+strings.TrimPrefix(available.Tag, "mac-v")+"?"))
	send(alert, "setInformativeText:", str("Pulse will download the Mac beta from GitHub, verify the app and restart. Any active storage scan will stop. This beta is not notarized by Apple."))
	send(alert, "addButtonWithTitle:", str("Cancel"))
	send(alert, "addButtonWithTitle:", str("Install and restart"))
	if send(alert, "runModal") != 1001 {
		active = false
		return
	}
	reportUpdate(updateState{Busy: true, Message: "Downloading and verifying…"})
	go func(o offer) { events <- performUpdate(o) }(available)
}
func performUpdate(o offer) updateState {
	fail := func(msg string) updateState { return updateState{Message: msg, Ready: true, Tag: o.Tag} }
	exe, e := os.Executable()
	if e != nil || !strings.HasSuffix(exe, ".app/Contents/MacOS/Pulse") || strings.Contains(exe, "/AppTranslocation/") {
		return fail("Move Pulse to Applications and reopen it first.")
	}
	appPath := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	data, e := get(o.File.URL, o.File.Size)
	if e != nil {
		return fail("Download failed. Check your connection.")
	}
	tmp, e := os.MkdirTemp(filepath.Dir(appPath), ".Pulse-update-")
	if e != nil {
		return fail("Pulse needs a writable folder. Try your user Applications folder.")
	}
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(tmp)
		}
	}()
	if unpack(data, o.File, tmp) != nil {
		return fail("Update failed archive verification.")
	}
	staged := filepath.Join(tmp, "Pulse.app")
	if exec.Command("/usr/bin/codesign", "--verify", "--strict", "-R=identifier \"io.github.emptyv0id-boop.pulse\"", staged).Run() != nil {
		return fail("macOS couldn’t verify the downloaded app.")
	}
	// Swap on the same volume, with the running copy intact until launch succeeds.
	symbol, e := purego.Dlsym(purego.RTLD_DEFAULT, "renamex_np")
	if e != nil {
		return fail("This Mac doesn’t support in-place installation.")
	}
	var swap func(string, string, uint32) int32
	purego.RegisterFunc(&swap, symbol)
	if swap(appPath, staged, 2) != 0 {
		return fail("Couldn’t replace Pulse. Check folder permissions.")
	}
	if exec.Command("/usr/bin/open", "-n", appPath).Run() != nil {
		if swap(appPath, staged, 2) != 0 {
			keep = true
			return fail("Restart failed. Previous copy saved in " + tmp)
		}
		return fail("Restart failed. Restored the original version.")
	}
	return updateState{Message: "Restarting…", Restart: true}
}
