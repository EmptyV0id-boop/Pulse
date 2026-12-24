package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"net/http/httptest"
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestPulseTrayMessages(t *testing.T) {
	if unsafe.Sizeof(trayIcon{}) != 976 || unsafe.Sizeof(trayClass{}) != 72 || unsafe.Sizeof(trayMessage{}) != 48 {
		t.Fatal("Windows x64 layout mismatch")
	}
	tray := newPulseTray(make(chan struct{}, 1))
	defer tray.close()
	if tray.hwnd == 0 {
		t.Fatal("tray window creation failed")
	}
	if tray.icon.icon == 0 {
		t.Fatal("missing icon")
	}
	postWindow.Call(tray.hwnd, trayCallback, 1, 0x202)
	select {
	case <-tray.open:
	case <-time.After(4 * time.Second):
		t.Fatal("click was not delivered")
	}
	// Emulate a successful shell registration on a non-interactive CI desktop.
	tray.installed.Store(true)
	d := &desktopOptions{tray: tray, background: true}
	if !d.silentStartup("--startup") || d.silentStartup("") || d.silentStartup("--after-update") || !d.keepAlive() {
		t.Fatal("startup policy")
	}
	msg, _, _ := notifyTaskbar.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	postWindow.Call(tray.hwnd, msg, 0, 0)
	postWindow.Call(tray.hwnd, trayCallback, 1, 0x401)
	select {
	case <-tray.open:
	case <-time.After(4 * time.Second):
		t.Fatal("keyboard message not handled")
	}
	if tray.installed.Load() {
		t.Fatal("must re-register after Explorer restart")
	}
	d.background = false
	if d.keepAlive() || d.silentStartup("--startup") {
		t.Fatal("background disabled")
	}
}

func TestPulseSingleInstance(t *testing.T) {
	name := fmt.Sprintf("Local\\Pulse.Test.%d", os.Getpid())
	h, ok := claimPulse(name, "")
	if !ok || h == 0 {
		t.Fatal("first launch")
	}
	if _, ok := claimPulse(name, "--startup"); ok {
		t.Fatal("second collector started")
	}
	if v, _ := windows.WaitForSingleObject(h, 0); v != uint32(windows.WAIT_TIMEOUT) {
		t.Fatal("startup requested a visible window")
	}
	time.AfterFunc(300*time.Millisecond, func() { windows.CloseHandle(h) })
	next, ok := claimPulse(name, "--after-update")
	if !ok || next == 0 {
		t.Fatal("restart did not acquire instance after shutdown")
	}
	windows.CloseHandle(next)
}

func TestPulseStartupPreferences(t *testing.T) {
	// Exercise registry and request handling without touching real startup settings.
	path := fmt.Sprintf("Software\\PulseTest-%d", os.Getpid())
	defer registry.DeleteKey(registry.CURRENT_USER, path)
	tray := &pulseTray{hwnd: 1}
	d := &desktopOptions{tray: tray, program: `C:\Test Folder\Pulse.exe`, settingsKey: path, loginKey: path}
	if d.startup() {
		t.Fatal("must be opt-in")
	}
	post := func(action string, authorized bool) int {
		r := httptest.NewRequest("POST", "/desktop?action="+action, nil)
		if authorized {
			r.Header.Set("X-Pulse", "1")
		}
		w := httptest.NewRecorder()
		d.endpoint(w, r)
		return w.Code
	}
	if post("startup-on", false) != 403 || d.startup() {
		t.Fatal("unauthorized startup")
	}
	if post("startup-on", true) != 200 || !d.startup() {
		t.Fatal("could not enable")
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		t.Fatal(e)
	}
	defer k.Close()
	if entry, _, _ := k.GetStringValue(startupName); entry != `"C:\Test Folder\Pulse.exe" --startup` {
		t.Fatal(entry)
	}
	if post("startup-off", true) != 200 || d.startup() {
		t.Fatal("could not remove")
	}
	if e = k.SetStringValue(startupName, "unrelated"); e != nil {
		t.Fatal(e)
	}
	if d.setStartup(true) == nil || d.setStartup(false) == nil {
		t.Fatal("must preserve an unrelated entry")
	}
	tray.installed.Store(true)
	if post("tray-on", true) != 200 || !d.background {
		t.Fatal("tray preference")
	}
	tray.installed.Store(false)
	if post("tray-off", true) != 200 || d.background {
		t.Fatal("tray preference removal")
	}
	if v, _, err := k.GetIntegerValue("RunInBackground"); err != nil || v != 0 {
		t.Fatal(v, err)
	}
}
