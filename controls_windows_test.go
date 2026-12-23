package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestStorageWindows(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "test.mp4"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	var got storageReport
	scanStorage(context.Background(), dir, skipStorage, func(s storageReport) { got = s })
	if got.Count != 1 || got.Categories["Video"] != 4 {
		t.Fatalf("Windows file metadata: %+v", got)
	}
	r := httptest.NewRequest("POST", "/scan", strings.NewReader(`{"Drive":"../other"}`))
	r.Header.Set("X-Pulse", "1")
	w := httptest.NewRecorder()
	storageAPI(w, r, "scan")
	if w.Code != 400 {
		t.Fatal("drive path not rejected")
	}
}
func TestCloseRestrictions(t *testing.T) {
	for _, body := range []string{`{"pid":1}`, `{"token":"missing"}`, `{"token":"expired"}`} {
		tickets["expired"] = closeTicket{at: time.Now().Add(-2 * time.Minute)}
		r := httptest.NewRequest("POST", "/close-app", strings.NewReader(body))
		r.Header.Set("X-Pulse", "1")
		w := httptest.NewRecorder()
		requestClose(w, r)
		if w.Code != 409 {
			t.Fatal(w.Code)
		}
	}
	if _, ok := eligibleWindow(0, ""); ok {
		t.Fatal("invalid window")
	}
	if unsafe.Sizeof(adapterDesc{}) != 304 || unsafe.Sizeof(videoInfo{}) != 56 {
		t.Fatal("unexpected graphics ABI")
	}
	if _, ok := matchGPU("This adapter does not exist"); ok {
		t.Fatal("unexpected GPU match")
	}
}

func TestAdapterEnumeration(t *testing.T) {
	if unsafe.Sizeof(kmtAdapter{}) != 20 || unsafe.Sizeof(kmtList{}) != 16 || unsafe.Sizeof(kmtRequest{}) != 24 || unsafe.Sizeof(pciAddress{}) != 12 {
		t.Fatal("unexpected adapter ABI")
	}
	t.Log("Windows adapter count", len(windowsDevices()))
}
