package main

import (
	"bufio"
	"context"
	_ "embed"
	"golang.org/x/sys/windows"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
	p.sample = func() M {
		h, _ := latest.Load().(M)
		if stamp, ok := h["sampledAt"].(int64); !ok || time.Since(time.UnixMilli(stamp)) > 6*time.Second {
			return nil
		}
		lock.Lock()
		key := pinned
		lock.Unlock()
		return mobileData(h, key)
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
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		p.report(ctx, "", "Could not open the local phone service. Retry.")
		return
	}
	server := http.Server{Handler: p, ReadTimeout: 6 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 16384}
	defer server.Close()
	go server.Serve(ln)
	// A foreground Serve session goes away when Pulse stops. No LAN listener,
	// persistent proxy, Funnel or desktop dashboard routes.
	retryMobile(ctx, func() bool { return p.runServe(ctx, exe, ln.Addr().String()) },
		[]time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 30 * time.Second},
		func() {
			p.report(ctx, "", "Waiting for Tailscale or the previous Pulse window to close. Retrying automatically…")
		})
}
func (p *phoneHub) runServe(ctx context.Context, exe, addr string) bool {
	cmd := hidden(ctx, exe, "serve", "--https=8443", "http://"+addr)
	pipe, e := cmd.StdoutPipe()
	if e != nil {
		p.report(ctx, "", "Cannot read Tailscale status.")
		return false
	}
	cmd.Stderr = cmd.Stdout
	if cmd.Start() != nil {
		p.report(ctx, "", "Cannot start Tailscale Serve. Check Tailscale and retry.")
		return false
	}
	scanner := bufio.NewScanner(pipe)
	private := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "Available on the internet") {
			cmd.Process.Kill()
			cmd.Wait()
			p.report(ctx, "", "Public sharing refused. Check Tailscale settings before retrying.")
			return false
		}
		if strings.Contains(line, "Available within your tailnet") {
			private = true
		}
		if u := approvalURL.FindString(line); u != "" {
			p.report(ctx, "", "Enable private HTTPS in your browser, then return to Pulse. "+u)
		}
		if u := serveAddress.FindString(line); private && u != "" {
			p.report(ctx, u+"/", "Private link ready")
		}
	}
	cmd.Wait()
	p.report(ctx, "", "Serve stopped. Check Tailscale sign-in, HTTPS approval and whether port 8443 is already in use, then retry.")
	return true
}
