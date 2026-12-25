package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

//go:embed widget.js
var widgetSource string

func widgetSecret() string {
	var b [32]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// The script contains a single-use ticket. Only a digest of the independent
// widget credential persists on the PC. It cannot authorize dashboard routes.
func (p *phoneHub) widgetRequest(w http.ResponseWriter, r *http.Request, origin string) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/widget/setup" || r.URL.Path == "/widget/revoke" {
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Pulse") != "1" || serveAddress.FindString(origin) != origin || origin == "" {
			w.WriteHeader(403)
			return
		}
		owner := p.session(r)
		p.mu.Lock()
		defer p.mu.Unlock()
		if owner == "" || p.hash != owner || !p.enabled {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/widget/revoke" {
			if p.savePair(p.hash, "") != nil {
				w.WriteHeader(500)
				return
			}
			p.ticket, p.widgetHash = "", ""
			w.WriteHeader(204)
			return
		}
		key := widgetSecret()
		p.ticket = phoneDigest(key)
		p.ticketUntil = time.Now().Add(5 * time.Minute)
		source := strings.NewReplacer("__SITE__", origin, "__TICKET__", key).Replace(widgetSource)
		json.NewEncoder(w).Encode(M{"script": source})
		return
	}
	digest := phoneDigest(r.Header.Get("X-Pulse-Widget"))
	p.mu.Lock()
	if r.URL.Path == "/widget/activate" && r.Method == "POST" {
		defer p.mu.Unlock()
		if !p.enabled || p.hash == "" || !time.Now().Before(p.ticketUntil) || subtle.ConstantTimeCompare([]byte(digest), []byte(p.ticket)) != 1 {
			w.WriteHeader(401)
			return
		}
		token := widgetSecret()
		next := phoneDigest(token)
		if p.savePair(p.hash, next) != nil {
			w.WriteHeader(500)
			return
		}
		p.widgetHash, p.ticket = next, ""
		json.NewEncoder(w).Encode(M{"key": token})
		return
	}
	ok := p.enabled && p.hash != "" && subtle.ConstantTimeCompare([]byte(digest), []byte(p.widgetHash)) == 1
	p.mu.Unlock()
	if r.URL.Path != "/widget/stats" || r.Method != "GET" {
		w.WriteHeader(404)
		return
	}
	if !ok {
		w.WriteHeader(401)
		return
	}
	snap := p.sample()
	if snap == nil {
		w.WriteHeader(503)
		return
	}
	out := M{}
	for _, field := range []string{"mac","batterylevel","fps", "cpu", "ct", "load", "gt", "ram", "memory", "vram", "total"} {
		if v, found := snap[field]; found {
			out[field] = v
		}
	}
	json.NewEncoder(w).Encode(out)
}
