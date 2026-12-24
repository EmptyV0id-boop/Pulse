package main

import (
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	trayCallback = 0x8001
	wmClose      = 0x10
	wmDestroy    = 2
	menuOpen     = 1
	menuQuit     = 2
)

// Windows x64 window class, message and NOTIFYICONDATAW layouts.
type trayClass struct {
	style                         uint32
	proc                          uintptr
	classExtra, windowExtra       int32
	instance, icon, cursor, brush uintptr
	menu, name                    *uint16
}
type trayMessage struct {
	hwnd      uintptr
	msg       uint32
	w, l      uintptr
	timestamp uint32
	x, y      int32
	private   uint32
}
type trayIcon struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloon             uintptr
}

var trayNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")
var defaultWindow = userDLL.NewProc("DefWindowProcW")
var createWindow = userDLL.NewProc("CreateWindowExW")
var getMessage = userDLL.NewProc("GetMessageW")
var dispatchMessage = userDLL.NewProc("DispatchMessageW")
var foregroundWindow = userDLL.NewProc("SetForegroundWindow")
var notifyTaskbar = userDLL.NewProc("RegisterWindowMessageW")

type pulseTray struct {
	hwnd      uintptr
	icon      trayIcon
	installed atomic.Bool
	open      chan struct{}
	quit      chan struct{}
	done      chan struct{}
}

func newPulseTray(quit chan struct{}) *pulseTray {
	t := &pulseTray{open: make(chan struct{}, 1), quit: quit, done: make(chan struct{})}
	ready := make(chan struct{})
	go t.loop(ready)
	<-ready
	return t
}
func (t *pulseTray) loop(ready chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.done)
	taskbar, _, _ := notifyTaskbar.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	proc := syscall.NewCallback(func(hwnd, msg, w, l uintptr) uintptr {
		switch {
		case msg == trayCallback:
			switch l & 0xffff {
			case 0x202, 0x400, 0x401: // left button up, select or keyboard select
				select {
				case t.open <- struct{}{}:
				default:
				}
			case 0x205, 0x7b: // right button up or context menu
				t.menu()
			}
			return 0
		case taskbar != 0 && msg == taskbar:
			// The shell discards notification icons when Explorer restarts.
			t.installed.Store(false)
			return 0
		case msg == wmDestroy:
			userDLL.NewProc("PostQuitMessage").Call(0)
			return 0
		}
		result, _, _ := defaultWindow.Call(hwnd, msg, w, l)
		return result
	})
	instance, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	wc := trayClass{proc: proc, instance: instance, name: wide("PulseDesktopTrayWindow")}
	atom, _, _ := userDLL.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	atom = uintptr(uint16(atom))
	if atom == 0 {
		close(ready)
		return
	}
	defer userDLL.NewProc("UnregisterClassW").Call(atom, instance)
	// A hidden top-level window receives Explorer's TaskbarCreated broadcast.
	hwnd, _, _ := createWindow.Call(0x80, atom, 0, 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		close(ready)
		return
	}
	t.hwnd = hwnd
	icon, _, _ := userDLL.NewProc("LoadIconW").Call(instance, 1)
	if icon == 0 {
		icon, _, _ = userDLL.NewProc("LoadIconW").Call(0, 32512)
	}
	t.icon = trayIcon{hwnd: hwnd, id: 1, flags: 7, callback: trayCallback, icon: icon}
	t.icon.size = uint32(unsafe.Sizeof(t.icon))
	copy(t.icon.tip[:], syscall.StringToUTF16("Pulse · Open dashboard"))
	close(ready)
	var msg trayMessage
	for {
		n, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(n) <= 0 {
			return
		}
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func (t *pulseTray) menu() {
	menu, _, _ := userDLL.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer userDLL.NewProc("DestroyMenu").Call(menu)
	add := userDLL.NewProc("AppendMenuW")
	add.Call(menu, 0, menuOpen, uintptr(unsafe.Pointer(wide("Open Pulse"))))
	add.Call(menu, 0x800, 0, 0)
	add.Call(menu, 0, menuQuit, uintptr(unsafe.Pointer(wide("Quit Pulse"))))
	var point struct{ x, y int32 }
	userDLL.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point)))
	foregroundWindow.Call(t.hwnd)
	choice, _, _ := userDLL.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(point.x), uintptr(point.y), 0, t.hwnd, 0)
	postWindow.Call(t.hwnd, 0, 0, 0)
	switch choice {
	case menuOpen:
		select {
		case t.open <- struct{}{}:
		default:
		}
	case menuQuit:
		bench.mu.Lock()
		active := bench.running != nil
		bench.mu.Unlock()
		if active {
			answer, _, _ := userDLL.NewProc("MessageBoxW").Call(t.hwnd, uintptr(unsafe.Pointer(wide("Quit Pulse and discard the active benchmark?"))), uintptr(unsafe.Pointer(wide("Pulse"))), 0x124)
			if answer != 6 {
				return
			}
		}
		select {
		case t.quit <- struct{}{}:
		default:
		}
	}
}

// Call from the lifecycle controller only. Retry if Explorer isn't ready yet.
func (t *pulseTray) show(on bool) bool {
	if t.hwnd == 0 {
		return false
	}
	if t.installed.Load() == on {
		return on
	}
	if !on {
		trayNotify.Call(2, uintptr(unsafe.Pointer(&t.icon)))
		t.installed.Store(false)
		return false
	}
	ok, _, _ := trayNotify.Call(0, uintptr(unsafe.Pointer(&t.icon)))
	t.installed.Store(ok != 0)
	return ok != 0
}
func (t *pulseTray) close() {
	t.show(false)
	if t.hwnd != 0 {
		postWindow.Call(t.hwnd, wmClose, 0, 0)
	}
	select {
	case <-t.done:
	case <-time.After(time.Second):
	}
}

// Reopening Pulse should reveal its dashboard rather than launch another sampler.
func activatePulse() bool {
	var handles []windows.HWND
	if windows.EnumWindows(enumVisible, unsafe.Pointer(&handles)) != nil {
		return false
	}
	for _, h := range handles {
		var title [128]uint16
		windowTitle.Call(uintptr(h), uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
		if !strings.HasPrefix(windows.UTF16ToString(title[:]), "Pulse | Gaming monitor") {
			continue
		}
		if n, _, _ := userDLL.NewProc("IsIconic").Call(uintptr(h)); n != 0 {
			userDLL.NewProc("ShowWindowAsync").Call(uintptr(h), 9)
		}
		foregroundWindow.Call(uintptr(h))
		return true
	}
	return false
}
func pulseInstance(arg string) (windows.Handle, bool) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return 0, true
	}
	return claimPulse("Local\\Pulse.Desktop."+u.User.Sid.String(), arg)
}
func claimPulse(name, arg string) (windows.Handle, bool) {
	deadline := time.Now().Add(20 * time.Second)
	for {
		h, err := windows.CreateEvent(nil, 0, 0, wide(name))
		if err == nil {
			return h, true
		}
		if err != windows.ERROR_ALREADY_EXISTS {
			if err == windows.ERROR_ACCESS_DENIED {
				if arg != "--startup" {
					activatePulse()
				}
				return 0, false
			}
			return 0, true
		}
		if arg == "--after-update" {
			windows.CloseHandle(h)
			if time.Now().After(deadline) {
				alert("An earlier Pulse is still running. Quit it from the tray, then open Pulse again.")
				return 0, false
			}
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if arg != "--startup" && !activatePulse() {
			windows.SetEvent(h)
		}
		windows.CloseHandle(h)
		return 0, false
	}
}
