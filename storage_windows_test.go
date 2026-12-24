package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPhoneStorageScope(t *testing.T) {
	canceled := false
	storage.Lock()
	storage.owner = "first"
	storage.cancel = func() { canceled = true }
	storage.data = []byte(`{"Drive":"private"}`)
	storage.Unlock()
	defer func() { storage.Lock(); storage.owner = ""; storage.cancel = nil; storage.data = nil; storage.Unlock() }()
	call := func(owner, op string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/disk/"+op, strings.NewReader(`{"Drive":"C:/Windows"}`))
		r.Header.Set("X-Pulse", "1")
		w := httptest.NewRecorder()
		storageForSession(w, r, op, owner)
		return w
	}
	if call("second", "storage").Body.String() != `{"Busy":true}` || call("second", "cancel").Code != 409 || canceled {
		t.Fatal("cross-pair access")
	}
	if call("first", "scan").Code != 400 {
		t.Fatal("accepted arbitrary folder")
	}
	if !strings.Contains(call("first", "storage").Body.String(), "private") || call("first", "cancel").Code != 204 || !canceled {
		t.Fatal("scan owner")
	}
}
