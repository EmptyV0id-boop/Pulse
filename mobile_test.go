package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMobile(t *testing.T) {
	const site = "https://pc.example.ts.net:8443"
	h := &phoneHub{file: filepath.Join(t.TempDir(), "pair"), enabled: true, address: site + "/", sample: func() M {
		return mobileData(M{"cpu": 55, "cpuInfo": "SECRET", "games": M{"SECRET.exe": M{"title": "Game", "fps": 120.0, "pid": 91023}}}, "")
	}}
	req := func(method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, site+path, strings.NewReader(body))
		r.Header.Set("Origin", site)
		r.Header.Set("X-Pulse", "1")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		if strings.HasPrefix(path, "/admin") {
			h.desktop(w, r)
		} else {
			h.ServeHTTP(w, r)
		}
		return w
	}
	h.touch, h.app = []byte("touch"), []byte("app")
	for path, want := range map[string]string{"/touch-131.png": "touch", "/apple-touch-icon.png": "touch", "/app-131.png": "app"} {
		w := req("GET", path, "", nil)
		if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Body.String() != want {
			t.Fatal(path)
		}
	}
	if !strings.Contains(req("GET", "/", "", nil).Body.String(), "/touch-131.png") || !strings.Contains(req("GET", "/app.webmanifest?v=131", "", nil).Body.String(), "/app-131.png") {
		t.Fatal("missing home screen artwork")
	}
	if serveAddress.FindString("Available on "+site+"/") != site {
		t.Fatal("url")
	}
	if req("GET", "/stats", "", nil).Code != 401 {
		t.Fatal("unpaired access")
	}
	for _, path := range []string{"/data", "/quit", "/install", "/mobile", "/prefs", "/memory-apps", "/service-install"} {
		if req("POST", path, "", nil).Code != 404 {
			t.Fatal(path)
		}
	}
	code := func() string {
		req("POST", "/admin?action=code", "", nil)
		if len(h.pin) != 6 {
			t.Fatal("pin")
		}
		return h.pin
	}
	pin := code()
	if r := req("POST", "/admin?action=qr", "", nil); r.Code != 200 || !strings.HasPrefix(r.Body.String(), "\x89PNG") {
		t.Fatal("qr")
	}
	for i := 0; i < 5; i++ {
		if req("POST", "/pair", "bad", nil).Code != 403 {
			t.Fatal("attempts")
		}
	}
	if req("POST", "/pair", pin, nil).Code != 403 {
		t.Fatal("lockout")
	}
	pin = code()
	h.expires = time.Now().Add(-time.Second)
	if req("POST", "/pair", pin, nil).Code != 403 {
		t.Fatal("expired")
	}
	pin = code()
	r := httptest.NewRequest("POST", site+"/pair", strings.NewReader(pin))
	r.Header.Set("Origin", "https://evil.invalid")
	r.Header.Set("X-Pulse", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("origin")
	}
	pair := func(pin string) *http.Cookie {
		response := req("POST", "/pair", pin, nil)
		if response.Code != 204 {
			t.Fatal(response.Body.String())
		}
		cookie := response.Result().Cookies()[0]
		if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
			t.Fatal("cookie")
		}
		return cookie
	}
	h.artwork = func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }
	if req("GET", "/app-icon?id=abc", "", nil).Code != 401 {
		t.Fatal("unpaired artwork")
	}
	calls := 0
	h.apps = func() M {
		calls++
		return M{"ram": []appMemory{{"Steam", 1234, 2}}, "vram": make([]appMemory, 10), "icons": map[string]string{"Steam": strings.Repeat("a", 64), "SECRET": strings.Repeat("b", 64)}, "closable": "SECRET", "pid": 42, "vramReason": "SECRET"}
	}
	if req("GET", "/top-apps", "", nil).Code != 401 || calls != 0 {
		t.Fatal("unpaired apps")
	}
	h.disk = func(w http.ResponseWriter, r *http.Request, op, owner string) {
		if owner == "" || owner != h.hash {
			t.Fatal("wrong scan owner")
		}
		w.WriteHeader(204)
	}
	for _, op := range []string{"drives", "storage", "scan", "cancel"} {
		method := "GET"
		if op == "scan" || op == "cancel" {
			method = "POST"
		}
		if req(method, "/disk/"+op, "", nil).Code != 401 {
			t.Fatal("unpaired", op)
		}
	}
	c := pair(pin)
	for _, op := range []string{"drives", "storage", "scan", "cancel"} {
		method := "GET"
		if op == "scan" || op == "cancel" {
			method = "POST"
		}
		if req(method, "/disk/"+op, "", c).Code != 204 {
			t.Fatal("paired", op)
		}
	}
	if req("GET", "/disk/scan", "", c).Code != 403 || req("POST", "/disk/delete", "", c).Code != 404 {
		t.Fatal("disk route scope")
	}
	for _, origin := range []string{"", "https://evil.invalid"} {
		r := httptest.NewRequest("POST", site+"/disk/scan", nil)
		r.AddCookie(c)
		r.Header.Set("X-Pulse", "1")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("disk origin")
		}
	}

	if req("GET", "/app-icon?id=abc", "", c).Code != 204 {
		t.Fatal("paired artwork")
	}
	apps := req("GET", "/top-apps", "", c)
	body := apps.Body.String()
	if apps.Code != 200 || !strings.Contains(body, strings.Repeat("a", 64)) || !strings.Contains(body, "Steam") || strings.Contains(body, "SECRET") || strings.Contains(body, "pid") || strings.Count(body, "Processes") != 9 || calls != 1 {
		t.Fatal(body)
	}
	if req("POST", "/close-app", "", c).Code != 404 {
		t.Fatal("phone controls")
	}

	if req("POST", "/pair", pin, nil).Code != 403 {
		t.Fatal("replay")
	}
	got := req("GET", "/stats", "", c)
	raw, _ := io.ReadAll(got.Body)
	if got.Code != 200 || strings.Contains(string(raw), "SECRET") || strings.Contains(string(raw), "pid") || !strings.Contains(string(raw), "Game") {
		t.Fatal(string(raw))
	}
	restored := phoneHub{file: h.file, launch: func(context.Context) {}}
	restored.restore()
	defer restored.stop()
	if !restored.enabled || restored.hash != phoneDigest(c.Value) {
		t.Fatal("persistence")
	}
	next := pair(code())
	if req("GET", "/stats", "", c).Code != 401 {
		t.Fatal("replaced phone")
	}
	req("POST", "/admin?action=off", "", nil)
	if req("GET", "/stats", "", next).Code != 503 {
		t.Fatal("revocation")
	}
}

func TestMobileUpgradeOverlap(t *testing.T) {
	attempts := 0
	waits := 0
	retryMobile(context.Background(), func() bool { attempts++; return attempts < 4 }, []time.Duration{0, 0, 0, 0}, func() { waits++ })
	if attempts != 4 || waits != 3 {
		t.Fatal(attempts, waits)
	}
	ctx, cancel := context.WithCancel(context.Background())
	retryMobile(ctx, func() bool { attempts++; return true }, []time.Duration{time.Hour}, cancel)
	if attempts != 5 {
		t.Fatal(attempts)
	}
}

func TestMobileStartup(t *testing.T) {
	p := phoneHub{enabled: true, address: "https://pc.test.ts.net:8443/"}
	for path, want := range map[string]int{"/": 200, "/ready": 204, "/phone-worker.js": 200, "/stats": 401} {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest("GET", p.address+path[1:], nil))
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code)
		}
		if (path == "/" || path == "/ready") && w.Header().Get("X-Pulse-Page") != "mobile" {
			t.Fatal(path)
		}
	}
}
