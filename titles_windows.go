package main

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var versionDLL = syscall.NewLazyDLL(filepath.Join(system, "version.dll"))

// Read the local version resource as data. Do not load the game's code.
func productTitle(path string) string {
	size, _, _ := versionDLL.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(wide(path))), 0)
	if size == 0 || size > 4<<20 {
		return ""
	}
	data := make([]byte, size)
	ok, _, _ := versionDLL.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(wide(path))), 0, size, uintptr(unsafe.Pointer(&data[0])))
	if ok == 0 {
		return ""
	}
	query := func(field string) (*uint16, uint32) {
		var p *uint16
		var n uint32
		result, _, _ := versionDLL.NewProc("VerQueryValueW").Call(uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(wide(field))), uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n)))
		if result == 0 || p == nil {
			return nil, 0
		}
		return p, n
	}
	codes := []string{"040904b0", "040904e4"}
	if p, n := query(`\VarFileInfo\Translation`); n >= 4 {
		bytes := unsafe.Slice((*byte)(unsafe.Pointer(p)), 4)
		codes = append([]string{fmt.Sprintf("%04x%04x", binary.LittleEndian.Uint16(bytes), binary.LittleEndian.Uint16(bytes[2:]))}, codes...)
	}
	for _, field := range []string{"ProductName", "FileDescription"} {
		for _, code := range codes {
			p, n := query(`\StringFileInfo\` + code + `\` + field)
			if n > 0 && n < 512 {
				title := cleanTitle(syscall.UTF16ToString(unsafe.Slice(p, n)))
				if title != "" && !strings.EqualFold(title, fallbackTitle(filepath.Base(path))) {
					return title
				}
			}
		}
	}
	return ""
}

func lookupTitle(key, id string) string {
	pid, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return ""
	}
	h, err := syscall.OpenProcess(0x1000, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	var buf [32768]uint16
	n := uint32(len(buf))
	ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		return ""
	}
	path := syscall.UTF16ToString(buf[:n])
	if strings.HasPrefix(path, `\\`) || !strings.EqualFold(filepath.Base(path), key) {
		return ""
	}
	if title := steamTitle(path); title != "" {
		return title
	}
	return productTitle(path)
}

// Keep file I/O off the frame reader and the once-per-second sampler.
type titleRequest struct{ key, id string }
type titleResult struct {
	request titleRequest
	title   string
}
type titleLookup struct {
	jobs    chan titleRequest
	results chan titleResult
	cache   map[titleRequest]string
}

func newTitleLookup() *titleLookup {
	l := &titleLookup{make(chan titleRequest, 16), make(chan titleResult, 16), make(map[titleRequest]string)}
	go func() {
		for q := range l.jobs {
			title := lookupTitle(q.key, q.id)
			if title == "" {
				title = fallbackTitle(q.key)
			}
			l.results <- titleResult{q, title}
		}
	}()
	return l
}
func (l *titleLookup) apply(g M) {
	for len(l.results) > 0 {
		result := <-l.results
		l.cache[result.request] = result.title
	}
	for key, item := range g {
		v := item.(M)
		id, _ := v["pid"].(string)
		delete(v, "pid")
		if !strings.HasSuffix(strings.ToLower(key), ".exe") {
			continue
		}
		q := titleRequest{key, id}
		title, found := l.cache[q]
		if !found {
			if len(l.cache) > 256 {
				clear(l.cache)
			}
			select {
			case l.jobs <- q:
				l.cache[q] = ""
			default:
			}
		}
		if title == "" {
			title = fallbackTitle(key)
		}
		v["title"] = title
	}
}
