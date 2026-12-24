package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var extractIcon = windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconExW")
var gdi = windows.NewLazySystemDLL("gdi32.dll")

// Paint twice so both classic mask icons and alpha-blended icons work.
func iconPNG(path string) []byte {
	widePath, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var icon uintptr
	extractIcon.Call(uintptr(unsafe.Pointer(widePath)), 0, uintptr(unsafe.Pointer(&icon)), 0, 1)
	if icon == 0 {
		return nil
	}
	defer userDLL.NewProc("DestroyIcon").Call(icon)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return nil
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	const size = 32
	// BITMAPINFOHEADER: top-down, one plane, 32-bit BGRA.
	info := [10]int32{40, size, -size, 32<<16 | 1}
	var pixels *[size * size * 4]byte
	bitmap, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 {
		return nil
	}
	defer gdi.NewProc("DeleteObject").Call(bitmap)
	selectObject := gdi.NewProc("SelectObject")
	old, _, _ := selectObject.Call(dc, bitmap)
	if old == 0 || pixels == nil {
		return nil
	}
	defer selectObject.Call(dc, old)
	draw := func(bg byte) bool {
		for i := range pixels {
			pixels[i] = bg
		}
		ok, _, _ := userDLL.NewProc("DrawIconEx").Call(dc, 0, 0, icon, size, size, 0, 0, 3)
		gdi.NewProc("GdiFlush").Call()
		return ok != 0
	}
	if !draw(0) {
		return nil
	}
	black := *pixels
	if !draw(255) {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	visible := false
	for i := 0; i < len(black); i += 4 {
		a := 255 - max(0, int(pixels[i])-int(black[i]))
		if a == 0 {
			continue
		}
		visible = true
		for j := 0; j < 3; j++ {
			img.Pix[i+j] = min(byte(a), black[i+2-j])
		}
		img.Pix[i+3] = byte(a)
	}
	var buf bytes.Buffer
	if !visible || png.Encode(&buf, img) != nil {
		return nil
	}
	return buf.Bytes()
}

type appArtwork struct {
	id    string
	png   []byte
	until time.Time
}

var artworkMu sync.RWMutex
var artwork = map[string]appArtwork{}

// Paths come only from the local process snapshot. No path or PID is
// accepted from an HTTP request or exposed to the phone.
func processIcon(pid uint32, exe string) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var buf [4096]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	path := windows.UTF16ToString(buf[:n])
	if len(filepath.VolumeName(path)) != 2 || !strings.EqualFold(filepath.Base(path), exe) {
		return ""
	}
	artworkMu.RLock()
	cached := artwork[path]
	artworkMu.RUnlock()
	if time.Now().Before(cached.until) {
		return cached.id
	}
	data := iconPNG(path)
	entry := appArtwork{until: time.Now().Add(time.Minute)}
	if len(data) > 0 {
		entry = appArtwork{fmt.Sprintf("%x", sha256.Sum256(data)), data, time.Now().Add(30 * time.Minute)}
	}
	artworkMu.Lock()
	if len(artwork) >= 256 {
		oldest := path
		for k, v := range artwork {
			if oldest == path || v.until.Before(artwork[oldest].until) {
				oldest = k
			}
		}
		delete(artwork, oldest)
	}
	artwork[path] = entry
	artworkMu.Unlock()
	return entry.id
}

func rankedIcons(usage M, pids map[uint32]string, titles map[string]string) map[string]string {
	names := map[string]string{}
	for _, key := range []string{"ram", "vram"} {
		rows, _ := usage[key].([]appMemory)
		for _, r := range rows {
			names[strings.ToLower(r.Name)] = r.Name
		}
	}
	ids := make([]uint32, 0, len(pids))
	for pid := range pids {
		ids = append(ids, pid)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := pids[ids[i]], pids[ids[j]]
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		return ids[i] < ids[j]
	})
	icons := map[string]string{}
	for _, pid := range ids {
		exe := pids[pid]
		name := names[strings.ToLower(appName(exe, titles))]
		if name != "" && icons[name] == "" {
			if id := processIcon(pid, exe); id != "" {
				icons[name] = id
			}
		}
	}
	return icons
}

func serveAppIcon(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if r.Method == "GET" && len(id) == 64 {
		artworkMu.RLock()
		var data []byte
		for _, entry := range artwork {
			if entry.id == id {
				data = entry.png
				break
			}
		}
		artworkMu.RUnlock()
		if len(data) > 0 {
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "private, max-age=1800")
			w.Write(data)
			return
		}
	}
	http.NotFound(w, r)
}
