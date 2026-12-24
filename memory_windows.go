package main

import (
	"encoding/json"
	"golang.org/x/sys/windows"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// PDH_FMT_COUNTERVALUE_ITEM_W for Windows x64, including alignment padding.
type pdhMemoryItem struct {
	Name        *uint16
	Status, Pad uint32
	Value       int64
}

func memoryArray(h uintptr) []memoryCounter {
	if h == 0 {
		return nil
	}
	read := pdh.NewProc("PdhGetFormattedCounterArrayW")
	const large = 0x400
	const moreData = 0x800007d2
	for try := 0; try < 3; try++ {
		var size, count uint32
		rc, _, _ := read.Call(h, large, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
		if uint32(rc) != moreData || size == 0 || size > 16<<20 {
			return nil
		}
		buf := make([]byte, size)
		rc, _, _ = read.Call(h, large, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
		if uint32(rc) == moreData {
			continue
		}
		if rc != 0 || uintptr(count)*unsafe.Sizeof(pdhMemoryItem{}) > uintptr(len(buf)) {
			return nil
		}
		rows := make([]memoryCounter, 0, count)
		for _, v := range unsafe.Slice((*pdhMemoryItem)(unsafe.Pointer(&buf[0])), int(count)) {
			if v.Name != nil && v.Status <= 1 && v.Value > 0 {
				rows = append(rows, memoryCounter{windows.UTF16PtrToString(v.Name), v.Value})
			}
		}
		return rows
	}
	return nil
}
func processNames() map[uint32]string {
	out := map[uint32]string{}
	s, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return out
	}
	defer syscall.CloseHandle(s)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for e = syscall.Process32First(s, &entry); e == nil; e = syscall.Process32Next(s, &entry) {
		out[entry.ProcessID] = syscall.UTF16ToString(entry.ExeFile[:])
	}
	return out
}
func appUsage() M { return measureApps(true) }

// Only the local Windows UI can mint window action tokens.
func measureApps(desktop bool) M {
	titles := map[string]string{}
	pids := processNames()
	out := M{}

	ram, local, dedicated := appCounters()
	if snapshot, ok := latest.Load().(M); ok {
		if active, ok := snapshot["games"].(M); ok {
			for key, value := range active {
				if g, ok := value.(M); ok {
					if name, ok := g["title"].(string); ok {
						titles[strings.ToLower(key)] = name
					}
				}
			}
			if active["Minecraft (Java)"] != nil {
				titles["javaw.exe"] = "Minecraft (Java)"
			}
		}
	}
	rows := rankMemory(ram, nil, titles)
	out["ram"] = rows
	result := gpuApps(pids, titles, local, dedicated)
	out["vram"], out["filtered"] = result.rows, result.filtered
	out["vramSource"], out["vramReason"] = result.source, result.reason
	out["icons"] = rankedIcons(out, pids, titles)
	if desktop {
		out["closable"] = windowActions(rows, pids, titles)
	}
	return out
}

var memoryLock sync.Mutex

func memoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	if !memoryLock.TryLock() {
		http.Error(w, "Busy", 409)
		return
	}
	defer memoryLock.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(appUsage())
}

func appCounters() ([]memoryCounter, []memoryCounter, []memoryCounter) {
	var q uintptr

	rc, _, _ := pdh.NewProc("PdhOpenQueryW").Call(0, 0, uintptr(unsafe.Pointer(&q)))
	if rc != 0 {
		return nil, nil, nil
	}
	defer pdh.NewProc("PdhCloseQuery").Call(q)
	add := func(path string) uintptr {
		var h uintptr
		rc, _, _ := pdh.NewProc("PdhAddEnglishCounterW").Call(q, uintptr(unsafe.Pointer(wide(path))), 0, uintptr(unsafe.Pointer(&h)))
		if rc != 0 {
			return 0
		}
		return h
	}
	ram := add(`\Process(*)\Working Set - Private`)

	local := add(`\GPU Process Memory(*)\Local Usage`)
	dedicated := add(`\GPU Process Memory(*)\Dedicated Usage`)
	if rc, _, _ := pdh.NewProc("PdhCollectQueryData").Call(q); rc != 0 {
		return nil, nil, nil
	}
	return memoryArray(ram), memoryArray(local), memoryArray(dedicated)
}
