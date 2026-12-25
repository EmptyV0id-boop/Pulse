package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// A separate read-only credential lets a dashboard on another private
// Pulse origin fetch metrics without using cross-site browser cookies.
func (p *phoneHub) viewerAccess(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || serveAddress.FindString(origin) != origin {
		w.WriteHeader(403)
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		w.Header().Set("Access-Control-Allow-Headers", "X-Pulse-Viewer, X-Pulse")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(204)
		return false
	}
	if r.URL.Path == "/viewer/pair" {
		if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
			w.WriteHeader(403)
			return false
		}
		code, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 6))
		p.mu.Lock()
		defer p.mu.Unlock()
		if !p.enabled || p.viewerPin == "" || !time.Now().Before(p.viewerExpiry) || p.viewerTries < 1 {
			w.WriteHeader(403)
			return false
		}
		p.viewerTries--
		if err != nil || subtle.ConstantTimeCompare(code, []byte(p.viewerPin)) != 1 {
			w.WriteHeader(403)
			return false
		}
		token := widgetSecret()
		if !p.changeViewer(origin, phoneDigest(token)) {
			w.WriteHeader(500)
			return false
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(M{"token": token})
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Method != "GET" || !p.enabled || p.viewerOrigin != origin || subtle.ConstantTimeCompare([]byte(p.viewerHash), []byte(phoneDigest(r.Header.Get("X-Pulse-Viewer")))) != 1 {
		w.WriteHeader(401)
		return false
	}
	return true
}

// Caller holds p.mu. Don't discard a working link if saving failed.
func (p *phoneHub) changeViewer(origin, hash string) bool {
	prev, key := p.viewerOrigin, p.viewerHash
	p.viewerOrigin, p.viewerHash = origin, hash
	if p.savePair(p.hash, p.widgetHash) != nil {
		p.viewerOrigin, p.viewerHash = prev, key
		return false
	}
	p.viewerPin = ""
	return true
}
