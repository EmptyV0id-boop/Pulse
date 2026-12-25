package main

import (
	"github.com/ebitengine/purego/objc"
	"os"
	"path/filepath"
	"strings"
)

var statusItem id

func background() bool {
	return send(send(class("NSUserDefaults"), "standardUserDefaults"), "boolForKey:", str("PulseBackground")) != 0
}
func changeBackground(enable bool) {
	if enable && statusItem == 0 {
		statusItem = send(send(class("NSStatusBar"), "systemStatusBar"), "statusItemWithLength:", float64(-1))
		if statusItem == 0 {
			return
		}
		send(statusItem, "retain")
		send(send(statusItem, "button"), "setTitle:", str("Pulse"))
		menu := makeObj("NSMenu")
		entry := send(menu, "addItemWithTitle:action:keyEquivalent:", str("Show Pulse"), sel("showPulse:"), str(""))
		send(entry, "setTarget:", send(window, "delegate"))
		send(menu, "addItemWithTitle:action:keyEquivalent:", str("Quit Pulse"), sel("terminate:"), str(""))
		send(statusItem, "setMenu:", menu)
		send(menu, "release")
	} else if !enable && statusItem != 0 {
		send(send(class("NSStatusBar"), "systemStatusBar"), "removeStatusItem:", statusItem)
		send(statusItem, "release")
		statusItem = 0
	}
	send(send(class("NSUserDefaults"), "standardUserDefaults"), "setBool:forKey:", enable, str("PulseBackground"))
}
func showPulse(_ id, _ objc.SEL, _ id) {
	send(window, "makeKeyAndOrderFront:", id(0))
	send(app, "activateIgnoringOtherApps:", true)
}
func loginService() id {
	c := class("SMAppService")
	if c == 0 {
		return 0
	}
	return send(c, "mainAppService")
}

// SMAppService is authoritative even when changed outside Pulse.
func loginStatus() int { return int(send(loginService(), "status")) }
func toggleLogin() {
	svc := loginService()
	if svc == 0 {
		evaluate("loginNote('Login items unavailable.')")
		return
	}
	status := loginStatus()
	if status == 1 || status == 2 {
		if send(svc, "unregisterAndReturnError:", id(0)) == 0 {
			evaluate("loginNote('Could not remove Pulse. Check Login Items in System Settings.')")
		}
		return
	}
	exe, _ := os.Executable()
	if strings.Contains(exe, "/AppTranslocation/") || !strings.Contains(filepath.ToSlash(exe), "/Applications/") {
		evaluate("loginNote('Move Pulse to Applications and reopen it first.')")
		return
	}
	ok := send(svc, "registerAndReturnError:", id(0)) != 0
	status = loginStatus()
	if status == 1 || status == 2 || ok {
		changeBackground(true)
		if statusItem == 0 {
			evaluate("loginNote('Menu bar unavailable. Pulse will open its window instead.')")
		}
	} else {
		evaluate("loginNote('Registration failed. Open Login Items and add Pulse.app under Open at Login.')")
	}
}

// Render a small copy on the AppKit thread. Cache encoded pixels only.
var iconsByBundle = map[string]string{}

func appPNG(a id) string {
	key := text(send(a, "bundleIdentifier"))
	if key == "" {
		return ""
	}
	if icon, ok := iconsByBundle[key]; ok {
		return icon
	}
	src := send(a, "icon")
	if src == 0 {
		return ""
	}
	dst := send(send(class("NSImage"), "alloc"), "initWithSize:", struct{ W, H float64 }{32, 32})
	if dst == 0 {
		return ""
	}
	defer send(dst, "release")
	send(dst, "lockFocus")
	send(src, "drawInRect:", rect{0, 0, 32, 32})
	send(dst, "unlockFocus")
	data := send(dst, "TIFFRepresentation")
	if data == 0 {
		return ""
	}
	rep := send(class("NSBitmapImageRep"), "imageRepWithData:", data)
	png := send(rep, "representationUsingType:properties:", 4, send(class("NSDictionary"), "dictionary"))
	if send(png, "length") > 65536 {
		return ""
	}
	icon := text(send(png, "base64EncodedStringWithOptions:", 0))
	if len(iconsByBundle) >= 128 {
		clear(iconsByBundle)
	}
	iconsByBundle[key] = icon
	return icon
}
