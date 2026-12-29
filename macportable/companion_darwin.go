package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var phone *phoneHub
var qrSite string

func setupPhone() {
	phone = &phoneHub{icon: brand, touch: touch, app: launcher, apps: macApps, artwork: macIcon, disk: folder.serve, sample: func() M { return freshReading(&snapshot) }}
	if base, e := os.UserConfigDir(); e == nil {
		phone.file = filepath.Join(base, "Pulse", "mobile-v1")
	}
	phone.launch = func(ctx context.Context) {
		for _, exe := range []string{"/Applications/Tailscale.app/Contents/MacOS/Tailscale", "/usr/local/bin/tailscale", "/opt/homebrew/bin/tailscale"} {
			if i, e := os.Stat(exe); e == nil && i.Mode().IsRegular() && i.Mode()&0111 != 0 {
				phone.listenPrivate(ctx, exe)
				return
			}
		}
		phone.report(ctx, "", "Install Tailscale in Applications, sign in and retry.")
	}
	phone.restore()
}
func serveCommand(ctx context.Context, exe, addr string) *exec.Cmd {
	c := exec.CommandContext(ctx, exe, "serve", "--https=8443", "http://"+addr)
	c.Env = append(os.Environ(), "TAILSCALE_BE_CLI=1")
	return c
}
func phoneAction(op string) {
	if op == "share" {
		phone.mu.Lock()
		owner := phone.hash
		phone.mu.Unlock()
		if owner != "" {
			panel := send(class("NSOpenPanel"), "openPanel")
			send(panel, "setCanChooseFiles:", false)
			send(panel, "setCanChooseDirectories:", true)
			send(panel, "setPrompt:", str("Allow phone scans"))
			if send(panel, "runModal") == 1 {
				folder.grant(text(send(send(panel, "URL"), "path")), owner)
			}
		}
		op = "status"
	}
	if op == "clear" || op == "off" {
		folder.grant("", "")
		if op == "clear" {
			op = "status"
		}
	}
	call := func(action string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://localhost/mobile?action="+action, nil)
		req.Header.Set("X-Pulse", "1")
		w := httptest.NewRecorder()
		phone.desktop(w, req)
		return w
	}
	d := M{}
	res := call(op)
	if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &d) != nil {
		evaluate("phoneError()")
		return
	}
	site, _ := d["url"].(string)
	if site != "" && site != qrSite {
		if qr := call("qr"); qr.Code == 200 {
			d["qr"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(qr.Body.Bytes())
		}
	}
	qrSite = site
	phone.mu.Lock()
	owner := phone.hash
	phone.mu.Unlock()
	folder.Lock()
	if folder.root != "" && folder.owner == owner {
		d["folder"] = folder.root
	}
	folder.Unlock()
	d["background"] = statusItem != 0
	status := loginStatus()
	d["login"] = status == 1
	d["pending"] = status == 2
	b, _ := json.Marshal(d)
	evaluate("phoneStatus(" + string(b) + ")")
}

var lastSample M
var chipName string
var drives []M
var refreshDrives time.Time

func takeSample() M {
	now := time.Now()
	data := sample()
	data["sampledAt"] = now.UnixMilli()
	lastSample = data
	stats := macStats(data)
	if now.After(refreshDrives) {
		chipName, _ = syscall.Sysctl("machdep.cpu.brand_string")
		drives = macDiskModels()
		refreshDrives = now.Add(15 * time.Minute)
	}
	data["chip"], data["drives"] = chipName, drives
	stats["model"], stats["gpu"] = chipName, chipName
	stats["specs"] = M{"Cores": data["cores"], "Drives": drives}
	snapshot.Store(&reading{now, stats})
	lastTick = now
	return data
}
func servicePhone() {
	if phone == nil {
		return
	}
	phone.mu.Lock()
	enabled := phone.enabled
	phone.mu.Unlock()
	if shouldCollect(enabled, statusItem != 0, send(window, "isVisible") != 0, time.Since(lastTick)) {
		takeSample()
	}
	if !enabled {
		return
	}
	if appsUntil.Load() >= time.Now().Unix() {
		if old := topApps.Load(); old == nil || time.Since(old.at) > 2600*time.Millisecond {
			rows := []appMemory{}
			ids := map[string]string{}
			images := map[string][]byte{}
			for _, r := range listApps(false) {
				if img, err := base64.StdEncoding.DecodeString(r.Icon); err == nil && len(img) > 0 {
					id := phoneDigest(r.Icon)
					ids[strings.TrimSpace(r.Name)] = id
					images[id] = img
				}
				rows = append(rows, appMemory{strings.TrimSpace(r.Name), int64(r.Bytes), 1})
			}
			topApps.Store(&reading{time.Now(), M{"ram": rows, "icons": ids, "art": images}})
		}
	}
}

func macIcon(w http.ResponseWriter, r *http.Request) {
	images, _ := freshReading(&topApps)["art"].(map[string][]byte)
	b := images[r.URL.Query().Get("id")]
	if len(b) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(b)
}
