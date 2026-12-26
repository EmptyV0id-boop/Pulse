package main

import (
	"context"
	_ "embed"
	"golang.org/x/sys/windows"
	"os/exec"

	"os"
	"path/filepath"

	"time"
)

//go:embed mobile-180.png
var touchIcon []byte

//go:embed mobile-512.png
var appIcon []byte

func makePhone() *phoneHub {
	root, e := os.UserConfigDir()
	p := &phoneHub{icon: logo, touch: touchIcon, app: appIcon}
	if e == nil {
		p.file = filepath.Join(root, "Pulse", "mobile-v1")
	}
	var inventory specCache
	p.sample = func() M {
		h, _ := latest.Load().(M)
		if stamp, ok := h["sampledAt"].(int64); !ok || time.Since(time.UnixMilli(stamp)) > 6*time.Second {
			return nil
		}
		lock.Lock()
		key := pinned
		lock.Unlock()
		data := mobileData(h, key)
		data["specs"] = inventory.read(readInventory)
		return data
	}
	p.apps = func() M {
		if !memoryLock.TryLock() {
			return nil
		}
		defer memoryLock.Unlock()
		return measureApps(false)
	}
	p.disk = storageForSession
	p.artwork = serveAppIcon
	p.launch = p.servePrivate
	p.restore()
	return p
}
func (p *phoneHub) servePrivate(ctx context.Context) {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	exe := filepath.Join(root, "Tailscale", "tailscale.exe")
	if err != nil || !exists(exe) {
		p.report(ctx, "", "Install Tailscale for Windows, sign in, then choose Retry.")
		return
	}
	p.listenPrivate(ctx, exe)
}
func serveCommand(ctx context.Context, exe, addr string) *exec.Cmd {
	return hidden(ctx, exe, "serve", "--https=8443", "http://"+addr)
}
