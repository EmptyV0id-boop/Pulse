package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDeviceSwitch(t *testing.T) {
	const pc = "https://second.example.ts.net:8443"
	const home = "https://main.example.ts.net:8443"
	sample := func() M { return M{"cpu": 42} }
	h := &phoneHub{enabled: true, address: pc + "/", file: filepath.Join(t.TempDir(), "mobile"), sample: sample, hash: phoneDigest("primary"), widgetHash: phoneDigest("widget")}
	admin := func(action string) {
		r := httptest.NewRequest("POST", pc+"/?action="+action, nil)
		r.Header.Set("X-Pulse", "1")
		w := httptest.NewRecorder()
		h.desktop(w, r)
		if w.Code != 200 {
			t.Fatal("admin", w.Code)
		}
	}
	call := func(method, path, origin, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, pc+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Pulse", "1")
		r.Header.Set("X-Pulse-Viewer", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := call("OPTIONS", "/stats", home, "", ""); w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != home {
		t.Fatal("preflight")
	}
	admin("viewer-code")
	code := h.viewerPin
	if call("POST", "/viewer/pair", "https://other.invalid", "", code).Code != 403 {
		t.Fatal("foreign origin")
	}
	h.viewerExpiry = time.Now().Add(-time.Minute)
	if call("POST", "/viewer/pair", home, "", code).Code != 403 {
		t.Fatal("expired")
	}
	admin("viewer-code")
	code = h.viewerPin
	if len(code) != 6 {
		t.Fatal("device code")
	}
	var auth struct{ Token string }
	json.Unmarshal(call("POST", "/viewer/pair", home, "", code).Body.Bytes(), &auth)
	if len(auth.Token) != 64 || call("POST", "/viewer/pair", home, "", code).Code != 403 {
		t.Fatal("replay")
	}
	h = &phoneHub{file: h.file, sample: sample, launch: func(context.Context) {}}
	h.restore()
	defer h.stop()
	h.address = pc + "/"
	if h.hash != phoneDigest("primary") || h.widgetHash != phoneDigest("widget") {
		t.Fatal("existing links")
	}
	if call(http.MethodGet, "/stats", home, auth.Token, "").Code != 200 || call("GET", "/stats", pc, auth.Token, "").Code != 401 {
		t.Fatal("binding")
	}
	for _, path := range []string{"/disk/scan", "/widget/setup", "/pair", "/admin"} {
		if call("POST", path, home, auth.Token, "").Code < 400 {
			t.Fatal("scope", path)
		}
	}
	admin("revoke-viewer")
	if call("GET", "/stats", home, auth.Token, "").Code != 401 {
		t.Fatal("revoke")
	}
}
