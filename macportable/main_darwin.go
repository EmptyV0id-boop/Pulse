package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

//go:embed dashboard.html
var html string

type id = objc.ID
type rect struct{ X, Y, W, H float64 }

var sel = objc.RegisterName

func class(s string) id                        { return id(objc.GetClass(s)) }
func send(o id, method string, args ...any) id { return o.Send(sel(method), args...) }
func str(s string) id                          { return send(class("NSString"), "stringWithUTF8String:", s) }
func text(o id) string {
	if o == 0 {
		return ""
	}
	return objc.Send[string](o, sel("UTF8String"))
}
func makeObj(name string) id { return send(class(name), "new") }
func load(name string) uintptr {
	lib, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
	if err != nil {
		panic(err)
	}
	return lib
}

var app, view, window id
var scanData atomic.Pointer[string]
var cancel context.CancelFunc
var lastScan *string
var lastTick time.Time
var targets = map[int]id{}

func evaluate(code string) { send(view, "evaluateJavaScript:completionHandler:", str(code), id(0)) }
func choose() {
	if cancel != nil {
		return
	}
	panel := send(class("NSOpenPanel"), "openPanel")
	send(panel, "setCanChooseFiles:", false)
	send(panel, "setCanChooseDirectories:", true)
	send(panel, "setAllowsMultipleSelection:", false)
	send(panel, "setPrompt:", str("Scan folder"))
	if send(panel, "runModal") != 1 {
		return
	}
	path := text(send(send(panel, "URL"), "path"))
	if path == "" {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	cancel = stop
	scanData.Store(nil)
	go scanStorage(ctx, path, func(f os.FileInfo) bool { return f.Mode()&os.ModeSymlink != 0 }, func(r storageReport) {
		b, _ := json.Marshal(r)
		s := string(b)
		scanData.Store(&s)
	})
}

type row struct {
	Name   string
	Icon   string
	appRef id
	PID    int
	Bytes  uint64
}

func listApps(desktop bool) []row {
	if desktop {
		for pid, o := range targets {
			send(o, "release")
			delete(targets, pid)
		}
	}
	list := send(send(class("NSWorkspace"), "sharedWorkspace"), "runningApplications")
	n := int(send(list, "count"))
	rows := []row{}
	for i := 0; i < n; i++ {
		a := send(list, "objectAtIndex:", i)
		if send(a, "activationPolicy") != 0 {
			continue
		}
		pid := int(int32(send(a, "processIdentifier")))
		if pid <= 0 {
			continue
		}
		var usage [64]uint64
		if procUsage(int32(pid), 2, &usage) != 0 || usage[9] == 0 {
			continue
		}
		name := text(send(a, "localizedName"))
		if name == "" {
			continue
		}
		if desktop && pid != os.Getpid() && text(send(a, "bundleIdentifier")) != "com.apple.finder" {
			targets[pid] = send(a, "retain")
		} else {
			pid = 0
		}
		rows = append(rows, row{Name: name, PID: pid, Bytes: usage[9], appRef: a})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Bytes > rows[j].Bytes
	})
	if len(rows) > 8 {
		rows = rows[:8]
	}
	for i := range rows {
		rows[i].Icon = appPNG(rows[i].appRef)
		rows[i].appRef = 0
	}
	return rows
}
func quitOne(pid int) {
	a := targets[pid]
	if a == 0 || send(a, "isTerminated") != 0 {
		return
	}
	send(a, "retain")
	defer send(a, "release")
	alert := makeObj("NSAlert")
	defer send(alert, "release")
	send(alert, "setMessageText:", str("Quit "+text(send(a, "localizedName"))+"?"))
	send(alert, "setInformativeText:", str("Save your work first. Recording or streaming could stop."))
	send(alert, "addButtonWithTitle:", str("Cancel"))
	send(alert, "addButtonWithTitle:", str("Quit"))
	if send(alert, "runModal") == 1001 && send(a, "isTerminated") == 0 {
		send(a, "terminate")
	}
}
func message(_ id, _ objc.SEL, _ id, msg id) {
	if send(send(msg, "frameInfo"), "isMainFrame") == 0 {
		return
	}
	req := text(send(msg, "body"))
	if strings.HasPrefix(req, "phone:") {
		op := strings.TrimPrefix(req, "phone:")
		switch op {
		case "background":
			changeBackground(!background())
			op = "status"
		case "settings":
			send(class("SMAppService"), "openSystemSettingsLoginItems")
			return
		case "login":
			toggleLogin()
			op = "status"
		case "status", "on", "off", "code", "viewer-code", "revoke-viewer", "clear", "share":
		default:
			return
		}
		phoneAction(op)
		return
	}
	switch req {
	case "display:compact", "display:standard":
		send(send(class("NSUserDefaults"), "standardUserDefaults"), "setBool:forKey:", req == "display:compact", str("PulseCompactDashboard"))
	case "checkUpdate":
		checkForUpdates()
	case "installUpdate":
		installUpdate()
	case "choose":
		choose()
	case "stop":
		if cancel != nil {
			cancel()
		}
	case "apps":
		b, _ := json.Marshal(listApps(true))
		evaluate("updateApps(" + string(b) + ")")
	case "tick", "storage":
		pollUpdates()
		if req == "tick" {
			if time.Since(lastTick) > 800*time.Millisecond {
				takeSample()
			}
			b, err := json.Marshal(lastSample)
			if err == nil {
				evaluate("update(" + string(b) + ")")
			}
		}
		if p := scanData.Load(); p != nil && p != lastScan {
			lastScan = p
			if !strings.Contains(*p, `"Running":true`) {
				if cancel != nil {
					cancel()
				}
				cancel = nil
			}
			evaluate("storage(" + *p + ")")
		}
	default:
		report := strings.HasPrefix(req, "report:")
		if report || (strings.HasPrefix(req, "csv:") && len(req) < 2<<20) {
			if len(req) >= 2<<20 {
				evaluate("savedComparisonReport('failed')")
				return
			}
			prefix, extension, offset := "Pulse-", ".csv", 4
			if report {
				prefix, extension, offset = "Pulse-Comparison-", ".txt", len("report:")
			}
			panel := send(class("NSSavePanel"), "savePanel")
			if report && panel == 0 {
				evaluate("savedComparisonReport('failed')")
				return
			}
			send(panel, "setNameFieldStringValue:", str(prefix+time.Now().Format("2006-01-02-150405")+extension))
			status := "canceled"
			if send(panel, "runModal") == 1 {
				url := send(panel, "URL")
				status = "failed"
				if send(str(req[offset:]), "writeToURL:atomically:encoding:error:", url, true, 4, id(0)) != 0 {
					status = "saved"
				}
			}
			if report {
				evaluate("savedComparisonReport(" + strconv.Quote(status) + ")")
			} else if status != "canceled" {
				evaluate("savedCSV(" + strconv.FormatBool(status == "saved") + ")")
			}
			return
		}
		if strings.HasPrefix(req, "quit:") {
			pid, _ := strconv.Atoi(req[5:])
			quitOne(pid)
		}
	}
}
func init() { runtime.LockOSThread() }
func main() {
	load("Cocoa")
	load("WebKit")
	load("ServiceManagement")
	setup()
	go watchStreamlabs(context.Background())
	pool := makeObj("NSAutoreleasePool")
	app = send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 0)
	bridge, err := objc.RegisterClass("PulseBridge", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: message},
		{Cmd: sel("showPulse:"), Fn: showPulse},
		{Cmd: sel("openPulseSettings:"), Fn: func(_ id, _ objc.SEL, _ id) {
			showPulse(0, sel("showPulse:"), 0)
			evaluate("openPulseSettings()")
		}},
		{Cmd: sel("mobileTick:"), Fn: func(_ id, _ objc.SEL, _ id) { servicePhone() }},
		{Cmd: sel("applicationShouldHandleReopen:hasVisibleWindows:"), Fn: func(_ id, _ objc.SEL, _ id, visible bool) bool {
			if !visible {
				showPulse(0, sel("showPulse:"), 0)
			}
			return true
		}},
		{Cmd: sel("applicationWillTerminate:"), Fn: func(_ id, _ objc.SEL, _ id) { phone.stop(); folder.grant("", "") }},
		{Cmd: sel("windowWillClose:"), Fn: func(_ id, _ objc.SEL, _ id) {
			if statusItem == 0 {
				send(app, "terminate:", id(0))
			}
		}},
	})
	if err != nil {
		panic(err)
	}
	handler := send(id(bridge), "new")
	menu := makeObj("NSMenu")
	item := makeObj("NSMenuItem")
	sub := makeObj("NSMenu")
	send(menu, "addItem:", item)
	send(item, "setSubmenu:", sub)
	settingsItem := send(sub, "addItemWithTitle:action:keyEquivalent:", str("Settings…"), sel("openPulseSettings:"), str(","))
	send(settingsItem, "setTarget:", handler)
	send(sub, "addItem:", send(class("NSMenuItem"), "separatorItem"))
	send(sub, "addItemWithTitle:action:keyEquivalent:", str("Hide Pulse"), sel("hide:"), str("h"))
	send(sub, "addItemWithTitle:action:keyEquivalent:", str("Quit Pulse"), sel("terminate:"), str("q"))
	send(app, "setMainMenu:", menu)
	// Let the window background extend behind the native traffic lights.
	const fullSizeContentView = 1 << 15
	frame := rect{0, 0, 930, 695}
	window = send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 15|fullSizeContentView, 2, false)
	send(window, "setTitle:", str("Pulse"))
	send(window, "setTitleVisibility:", 1) // Keep the window name for Mission Control.
	send(window, "setTitlebarAppearsTransparent:", true)
	send(window, "setTitlebarSeparatorStyle:", 1) // NSTitlebarSeparatorStyleNone
	surfaceColor := send(class("NSColor"), "colorWithSRGBRed:green:blue:alpha:", 9.0/255, 10.0/255, 15.0/255, 1.0)
	send(window, "setBackgroundColor:", surfaceColor)
	send(window, "setDelegate:", handler)
	setupPhone()
	send(app, "setDelegate:", handler)
	if background() {
		changeBackground(true)
	}
	send(class("NSTimer"), "scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:", 1.0, handler, sel("mobileTick:"), id(0), true)
	send(window, "setReleasedWhenClosed:", false)
	send(window, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", str("NSAppearanceNameDarkAqua")))
	config := makeObj("WKWebViewConfiguration")
	send(send(config, "userContentController"), "addScriptMessageHandler:name:", handler, str("pulse"))
	view = send(send(class("WKWebView"), "alloc"), "initWithFrame:configuration:", frame, config)
	send(view, "setUnderPageBackgroundColor:", surfaceColor)
	// Keep WebKit below the draggable title area even while scrolling. AppKit
	// updates the guide when the window is resized or enters full screen.
	root := send(window, "contentView")
	guide := send(window, "contentLayoutGuide")
	send(view, "setTranslatesAutoresizingMaskIntoConstraints:", false)
	send(root, "addSubview:", view)
	const (
		left, right, top, bottom = 1, 2, 3, 4
	)
	for _, edge := range []int{left, right, top, bottom} {
		constraint := send(class("NSLayoutConstraint"), "constraintWithItem:attribute:relatedBy:toItem:attribute:multiplier:constant:", view, edge, 0, guide, edge, 1.0, 0.0)
		send(constraint, "setActive:", true)
	}
	version := strings.Replace(strings.TrimPrefix(current, "mac-v"), "-beta.", " beta ", 1)
	page := strings.Replace(html, "Apple silicon · Mac beta", "Apple silicon · "+version, 1)
	if send(send(class("NSUserDefaults"), "standardUserDefaults"), "boolForKey:", str("PulseCompactDashboard")) != 0 {
		page = strings.Replace(page, `<html lang="en">`, `<html lang="en" class="compact">`, 1)
	}
	send(view, "loadHTMLString:baseURL:", str(page), id(0))
	send(window, "center")
	// Never hide the only way to reach Pulse if the status item failed.
	if !startInMenu(loginStatus(), statusItem != 0) {
		showPulse(0, sel("showPulse:"), 0)
	}
	send(pool, "drain")
	send(app, "run")
}
