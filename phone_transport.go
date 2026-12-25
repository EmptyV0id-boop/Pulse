//go:build windows || darwin

package main

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"strings"
	"time"
)

func (p *phoneHub) listenPrivate(ctx context.Context, exe string) {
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
	cmd := serveCommand(ctx, exe, addr)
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
