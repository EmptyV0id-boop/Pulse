package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestWidget(t *testing.T) {
	const site = "https://pc.example.ts.net:8443"
	sample := func() M { return M{"fps": 480, "cpu": 30, "title": "private", "apps": "private"} }
	h := &phoneHub{enabled: true, address: site + "/", hash: phoneDigest("paired"), sample: sample, file: filepath.Join(t.TempDir(), "mobile")}
	call := func(method, path, key string, paired bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, site+path, nil)
		if paired {
			r.AddCookie(&http.Cookie{Name: phoneCookie, Value: "paired"})
			r.Header.Set("Origin", site)
			r.Header.Set("X-Pulse", "1")
		}
		r.Header.Set("X-Pulse-Widget", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if call("POST", "/widget/setup", "", false).Code == 200 {
		t.Fatal("anonymous setup")
	}
	setup := func() string {
		w := call("POST", "/widget/setup", "", true)
		var response struct{ Script string }
		json.Unmarshal(w.Body.Bytes(), &response)
		match := regexp.MustCompile(`const ticket = "([0-9a-f]{64})"`).FindStringSubmatch(response.Script)
		if len(match) != 2 || !strings.Contains(response.Script, site) {
			t.Fatal("setup")
		}
		return match[1]
	}
	activate := func(key string) *httptest.ResponseRecorder { return call("POST", "/widget/activate", key, false) }
	expired := setup()
	h.ticketUntil = time.Now().Add(-time.Minute)
	if activate(expired).Code != 401 {
		t.Fatal("expired")
	}
	ticket := setup()
	var auth struct{ Key string }
	json.Unmarshal(activate(ticket).Body.Bytes(), &auth)
	if len(auth.Key) != 64 || activate(ticket).Code != 401 {
		t.Fatal("activation")
	}
	for _, path := range []string{"/stats", "/top-apps", "/disk/storage"} {
		if call("GET", path, auth.Key, false).Code == 200 {
			t.Fatal("widget scope")
		}
	}
	h = &phoneHub{file: h.file, launch: func(context.Context) {}, sample: sample}
	h.restore()
	defer h.stop()
	h.address = site + "/"
	w := call("GET", "/widget/stats", auth.Key, false)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "480") || strings.Contains(w.Body.String(), "private") {
		t.Fatal("restore/scope")
	}
	if call("POST", "/widget/revoke", "", true).Code != 204 || call("GET", "/widget/stats", auth.Key, false).Code != 401 || call("GET", "/stats", "", true).Code != 200 {
		t.Fatal("revocation")
	}
}
