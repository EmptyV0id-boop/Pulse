package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed phone.html
var phonePage []byte

//go:embed phone-worker.js
var recoveryWorker []byte

// The phone has a separate listener. Only the desktop can authorize pairing.
type phoneHub struct {
	viewerOrigin, viewerHash, viewerPin string
	viewerExpiry                        time.Time
	viewerTries                         int
	widgetHash, ticket                  string
	ticketUntil                         time.Time
	mu                                  sync.Mutex
	file                                string
	enabled                             bool
	hash                                string
	pin                                 string
	expires                             time.Time
	tries                               int
	address, notice                     string
	connected                           time.Time
	cancel                              context.CancelFunc
	workers                             sync.WaitGroup
	launch                              func(context.Context)
	artwork                             http.HandlerFunc
	disk                                func(http.ResponseWriter, *http.Request, string, string)
	sample, apps                        func() M
	icon, touch, app                    []byte
}

func mobileData(h M, chosen string) M {
	m := M{}
	for _, k := range strings.Fields("model gpu load gt watts clock cpu ct cw freq ram memory vram total down up read write busy fan memClock encoder decoder powerLimit cache commit commitLimit pagesIn reads writes queue readDelay writeDelay received sent") {
		if v, ok := h[k]; ok {
			m[k] = v
		}
	}
	if count, ok := h["threads"].(int); ok && count > 0 {
		loads := make([]any, min(count, 64))
		for i := range loads {
			loads[i] = h[fmt.Sprintf("thread%d", i)]
		}
		m["loads"] = loads
	}
	if s, ok := h["streamlabs"].(slSample); ok {
		m["sl"] = s
	}
	games, _ := h["games"].(M)
	if chosen == "" {
		chosen, _ = h["focused"].(string)
		if games[chosen] == nil {
			best := 0.0
			for key, row := range games {
				g, _ := row.(M)
				if f, _ := g["fps"].(float64); f > best {
					best = f
					chosen = key
				}
			}
		}
	}
	if g, ok := games[chosen].(M); ok {
		if !strings.HasSuffix(strings.ToLower(chosen), ".exe") {
			m["title"] = chosen
		}
		for _, k := range []string{"fps", "ms", "100", "1000", "title", "background", "waiting"} {
			if v, ok := g[k]; ok {
				m[k] = v
			}
		}
	}
	return m
}

func (p *phoneHub) save(hash string) error {
	widget := p.widgetHash
	if hash != p.hash {
		widget = ""
	}
	return p.savePair(hash, widget)
}
func (p *phoneHub) savePair(hash, widget string) error {
	if p.file == "" {
		return fmt.Errorf("no settings folder")
	}
	if e := os.MkdirAll(filepath.Dir(p.file), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p.file), "mobile-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if widget != "" || p.viewerHash != "" {
		hash += "\n" + widget
	}
	if p.viewerHash != "" {
		hash += "\n" + p.viewerOrigin + "\n" + p.viewerHash
	}
	_, e = f.WriteString("on\n" + hash)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p.file)
}
func (p *phoneHub) restore() {
	data, e := os.ReadFile(p.file)
	if e == nil && strings.HasPrefix(string(data), "on\n") {
		parts := strings.Split(string(data[3:]), "\n")
		p.hash = parts[0]
		if len(parts) > 1 {
			p.widgetHash = parts[1]
		}
		if len(parts) == 4 {
			p.viewerOrigin, p.viewerHash = parts[2], parts[3]
		}
		p.enabled = true
		p.start()
	}
}
func (p *phoneHub) start() {
	if p.cancel != nil {
		p.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.address = ""
	p.connected = time.Time{}
	p.notice = "Connecting to Tailscale…"
	p.workers.Add(1)
	go func() { defer p.workers.Done(); p.launch(ctx) }()
}
func (p *phoneHub) stop() {
	defer p.workers.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
	}
	p.enabled = false
	p.pin = ""
	p.address = ""
	p.connected = time.Time{}
}
func (p *phoneHub) desktop(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	switch r.URL.Query().Get("action") {
	case "on":
		if p.save(p.hash) != nil {
			http.Error(w, "Cannot save mobile settings", 500)
			return
		}
		p.enabled = true
		p.start()
	case "off":
		if e := os.Remove(p.file); e != nil && !os.IsNotExist(e) {
			http.Error(w, "Cannot remove mobile settings", 500)
			return
		}
		if p.cancel != nil {
			p.cancel()
		}
		p.enabled = false
		p.viewerOrigin, p.viewerHash, p.viewerPin = "", "", ""
		p.hash = ""
		p.widgetHash, p.ticket = "", ""
		p.address = ""
		p.pin = ""
		p.notice = ""
		p.connected = time.Time{}
	case "revoke-viewer":
		if p.enabled && !p.changeViewer("", "") {
			w.WriteHeader(500)
			return
		}
	case "code", "viewer-code":
		if p.enabled && p.address != "" {
			n, e := rand.Int(rand.Reader, big.NewInt(1000000))
			if e != nil {
				http.Error(w, "Try again", 500)
				return
			}
			if r.URL.Query().Get("action") == "viewer-code" {
				p.viewerPin = fmt.Sprintf("%06d", n.Int64())
				p.viewerExpiry = time.Now().Add(3 * time.Minute)
				p.viewerTries = 5
				p.pin = ""
				break
			}
			p.viewerPin = ""
			p.pin = fmt.Sprintf("%06d", n.Int64())
			p.tries = 5
			p.expires = time.Now().Add(3 * time.Minute)
		}
	case "qr":
		if p.address == "" {
			http.NotFound(w, r)
			return
		}
		png, e := qrcode.Encode(p.address, qrcode.Medium, 320)
		if e != nil {
			http.Error(w, "QR unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
		return
	case "status":
	default:
		http.NotFound(w, r)
		return
	}
	if !time.Now().Before(p.expires) {
		p.pin = ""
	}
	w.Header().Set("Content-Type", "application/json")
	if !time.Now().Before(p.viewerExpiry) || p.viewerTries == 0 {
		p.viewerPin = ""
	}
	json.NewEncoder(w).Encode(M{"viewerCode": p.viewerPin, "viewer": p.viewerOrigin, "on": p.enabled, "url": p.address, "notice": p.notice, "code": p.pin, "paired": p.hash != "", "live": time.Since(p.connected) < 6*time.Second})
}

const phoneCookie = "__Host-PulseMobile"

func phoneDigest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func (p *phoneHub) session(r *http.Request) string {
	c, err := r.Cookie(phoneCookie)
	if err != nil {
		return ""
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.enabled || p.hash == "" || subtle.ConstantTimeCompare([]byte(phoneDigest(c.Value)), []byte(p.hash)) != 1 {
		return ""
	}
	p.connected = time.Now()
	return p.hash
}

func (p *phoneHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' blob:; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self' https://*.ts.net:8443; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	p.mu.Lock()
	active := p.enabled && p.address != ""
	origin := strings.TrimSuffix(p.address, "/")
	p.mu.Unlock()
	if !active {
		http.Error(w, "Offline", 503)
		return
	}
	viewer := false
	switch r.URL.Path {
	case "/viewer/pair", "/stats", "/top-apps", "/app-icon":
		if r.URL.Path == "/viewer/pair" || r.Method == "OPTIONS" || r.Header.Get("X-Pulse-Viewer") != "" {
			if !p.viewerAccess(w, r) {
				return
			}
			viewer = true
		}
	}
	if strings.HasPrefix(r.URL.Path, "/widget/") {
		p.widgetRequest(w, r, origin)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/disk/") && p.disk != nil {
		op := strings.TrimPrefix(r.URL.Path, "/disk/")
		switch op {
		case "drives", "storage":
			if r.Method != "GET" {
				http.Error(w, "GET required", 405)
				return
			}
		case "scan", "cancel":
			if r.Method != "POST" || r.Header.Get("Origin") != origin {
				http.Error(w, "Forbidden", 403)
				return
			}
		default:
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Pulse") != "1" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin) {
			http.Error(w, "Forbidden", 403)
			return
		}
		owner := p.session(r)
		if owner == "" {
			http.Error(w, "Pair this phone", 401)
			return
		}
		p.disk(w, r, op, owner)
		return
	}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/ready":
			w.Header().Set("X-Pulse-Page", "mobile")
			w.WriteHeader(http.StatusNoContent)
			return
		case "/phone-worker.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write(recoveryWorker)
			return
		case "/":
			w.Header().Set("X-Pulse-Page", "mobile")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(phonePage)
			return
		case "/icon.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(p.icon)
			return
		case "/touch-131.png", "/apple-touch-icon.png", "/apple-touch-icon-precomposed.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(p.touch)
			return
		case "/app-131.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(p.app)
			return
		case "/app.webmanifest":
			w.Header().Set("Content-Type", "application/manifest+json")
			io.WriteString(w, `{"name":"Pulse","short_name":"Pulse","start_url":"/","display":"standalone","background_color":"#090a10","theme_color":"#090a10","icons":[{"src":"/app-131.png","type":"image/png","sizes":"512x512"}]}`)
			return
		case "/stats", "/top-apps", "/app-icon":
			if !viewer && p.session(r) == "" {
				http.Error(w, "Pair this phone", 401)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/app-icon" {
				if p.artwork == nil {
					http.NotFound(w, r)
					return
				}
				p.artwork(w, r)
				return
			}
			if r.URL.Path == "/top-apps" {
				if p.apps == nil || r.Header.Get("X-Pulse") != "1" || (!viewer && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin) {
					http.Error(w, "Forbidden", 403)
					return
				}
				usage := p.apps()
				if usage == nil {
					http.Error(w, "Busy", 409)
					return
				}
				// Keep desktop-only fields out even if the desktop response grows.
				icons, _ := usage["icons"].(map[string]string)
				visible := map[string]string{}
				result := M{"icons": visible}
				for _, key := range []string{"ram", "vram"} {
					rows, _ := usage[key].([]appMemory)
					rows = rows[:min(len(rows), 8)]
					result[key] = rows
					for _, row := range rows {
						if id := icons[row.Name]; len(id) == 64 {
							if _, err := hex.DecodeString(id); err == nil {
								visible[row.Name] = id
							}
						}
					}
				}
				result["filtered"], _ = usage["filtered"].(bool)
				result["source"], _ = usage["vramSource"].(string)
				json.NewEncoder(w).Encode(result)
				return
			}
			data := p.sample()
			if data == nil {
				http.Error(w, "Waiting for PC readings", 503)
				return
			}
			json.NewEncoder(w).Encode(data)
			return
		}
	}
	if r.Method != "POST" || r.URL.Path != "/pair" {
		http.NotFound(w, r)
		return
	}
	if r.Header.Get("Origin") != origin || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 6))
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.enabled || p.pin == "" || !time.Now().Before(p.expires) || p.tries <= 0 {
		http.Error(w, "Request a new code in Pulse settings.", 403)
		return
	}
	p.tries--
	if e != nil || subtle.ConstantTimeCompare(data, []byte(p.pin)) != 1 {
		if p.tries == 0 {
			p.pin = ""
		}
		http.Error(w, "Check the code or request a new one.", 403)
		return
	}
	var buf [32]byte
	rand.Read(buf[:])
	secret := hex.EncodeToString(buf[:])
	hash := phoneDigest(secret)
	if p.save(hash) != nil {
		http.Error(w, "Cannot save pairing on PC.", 500)
		return
	}
	p.hash = hash
	p.widgetHash, p.ticket = "", ""
	p.pin = ""
	p.connected = time.Time{}
	http.SetCookie(w, &http.Cookie{Name: phoneCookie, Value: secret, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 90 * 86400})
	w.WriteHeader(204)
}

var serveAddress = regexp.MustCompile(`https://[a-zA-Z0-9.-]+\.ts\.net:8443\b`)
var approvalURL = regexp.MustCompile(`https://login\.tailscale\.com/[a-zA-Z0-9/_.?=&%-]+`)

func (p *phoneHub) report(ctx context.Context, url, note string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ctx.Err() == nil && p.enabled {
		p.address = url
		p.notice = note
	}
}

// Updates briefly run two copies of Pulse. Give the old foreground Serve
// process time to release the port, without changing any Tailscale settings.
func retryMobile(ctx context.Context, run func() bool, delays []time.Duration, waiting func()) {
	for attempt := 0; ctx.Err() == nil; attempt++ {
		if !run() || ctx.Err() != nil || attempt >= len(delays) {
			return
		}
		waiting()
		select {
		case <-ctx.Done():
			return
		case <-time.After(delays[attempt]):
		}
	}
}
