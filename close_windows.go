package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var userDLL = windows.NewLazySystemDLL("user32.dll")
var windowOwner = userDLL.NewProc("GetWindow")
var windowTitle = userDLL.NewProc("GetWindowTextW")
var postWindow = userDLL.NewProc("PostMessageW")
var enumVisible = syscall.NewCallback(func(hwnd windows.HWND, data unsafe.Pointer) uintptr {
	if windows.IsWindowVisible(hwnd) {
		list := (*[]windows.HWND)(data)
		*list = append(*list, hwnd)
	}
	return 1
})

type windowRef struct {
	HWND    windows.HWND
	PID     uint32
	Created windows.Filetime
	Path    string
}
type closeTicket struct {
	at      time.Time
	windows []windowRef
}

var ticketMu sync.Mutex
var tickets = map[string]closeTicket{}

func eligibleWindow(hwnd windows.HWND, exe string) (windowRef, bool) {
	var empty windowRef
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == 0 || pid == uint32(os.Getpid()) || !windows.IsWindowVisible(hwnd) {
		return empty, false
	}
	owner, _, _ := windowOwner.Call(uintptr(hwnd), 4)
	if owner != 0 {
		return empty, false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return empty, false
	}
	defer windows.CloseHandle(h)
	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) != nil {
		return empty, false
	}
	defer token.Close()
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return empty, false
	}
	them, err := token.GetTokenUser()
	if err != nil || !them.User.Sid.Equals(me.User.Sid) || token.IsElevated() {
		return empty, false
	}
	var buf [4096]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return empty, false
	}
	path := windows.UTF16ToString(buf[:n])
	win, err := windows.GetWindowsDirectory()
	if err != nil || strings.HasPrefix(strings.ToLower(path), strings.ToLower(win)+"\\") || !strings.EqualFold(filepath.Base(path), exe) {
		return empty, false
	}
	switch strings.ToLower(exe) {
	case "pulse.exe", "pulsesensors.exe", "pulsecpusensors.exe", "presentmon.exe", "explorer.exe", "msedgewebview2.exe", "applicationframehost.exe", "nvidia overlay.exe", "gameoverlayui.exe", "shellexperiencehost.exe", "securityhealthsystray.exe":
		return empty, false
	}
	// Only examine a short caption locally to guard the dashboard window.
	var caption [96]uint16
	size, _, _ := windowTitle.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&caption[0])), uintptr(len(caption)))
	if size == 0 || strings.Contains(windows.UTF16ToString(caption[:]), "Pulse | Gaming monitor") {
		return empty, false
	}
	var created, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exit, &kernel, &user) != nil {
		return empty, false
	}
	return windowRef{hwnd, pid, created, path}, true
}

func windowActions(rows []appMemory, pids map[uint32]string, titles map[string]string) M {
	var handles []windows.HWND
	if windows.EnumWindows(enumVisible, unsafe.Pointer(&handles)) != nil {
		return nil
	}
	names := map[string]string{}
	for _, row := range rows {
		names[strings.ToLower(row.Name)] = row.Name
	}
	groups := map[string][]windowRef{}
	for _, hwnd := range handles {
		var pid uint32
		windows.GetWindowThreadProcessId(hwnd, &pid)
		exe := pids[pid]
		name := names[strings.ToLower(appName(exe, titles))]
		if name == "" {
			continue
		}
		if ref, ok := eligibleWindow(hwnd, exe); ok {
			groups[name] = append(groups[name], ref)
		}
	}
	ticketMu.Lock()
	defer ticketMu.Unlock()
	now := time.Now()
	for id, t := range tickets {
		if now.Sub(t.at) > time.Minute {
			delete(tickets, id)
		}
	}
	out := M{}
	for name, refs := range groups {
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil || len(tickets) >= 512 {
			continue
		}
		id := hex.EncodeToString(nonce[:])
		tickets[id] = closeTicket{now, refs}
		out[name] = M{"token": id, "count": len(refs)}
	}
	return out
}

func requestClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	var data struct{ Token string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&data) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	ticketMu.Lock()
	ticket, ok := tickets[data.Token]
	delete(tickets, data.Token)
	ticketMu.Unlock()
	if !ok || time.Since(ticket.at) > time.Minute {
		http.Error(w, "Refresh the list", 409)
		return
	}
	sent := 0
	for _, ref := range ticket.windows {
		if check, valid := eligibleWindow(ref.HWND, filepath.Base(ref.Path)); valid && check == ref {
			result, _, _ := postWindow.Call(uintptr(ref.HWND), 0x0010, 0, 0) // WM_CLOSE
			if result != 0 {
				sent++
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(M{"sent": sent, "count": len(ticket.windows)})
}
