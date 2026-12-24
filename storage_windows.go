package main

import (
	"context"
	"encoding/json"
	"golang.org/x/sys/windows"
	"net/http"
	"os"
	"sync"
	"syscall"
)

type driveInfo struct {
	Root        string
	Total, Free uint64
}

func availableDrives() []driveInfo {
	drives := []driveInfo{}
	mask, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + ":\\"
		typ := windows.GetDriveType(wide(root))
		if typ != windows.DRIVE_FIXED && typ != windows.DRIVE_REMOVABLE {
			continue
		}
		var d driveInfo
		d.Root = root
		if windows.GetDiskFreeSpaceEx(wide(root), nil, &d.Total, &d.Free) == nil && d.Total > 0 {
			drives = append(drives, d)
		}
	}
	return drives
}
func skipStorage(f os.FileInfo) bool {
	if f.Mode()&os.ModeSymlink != 0 {
		return true
	}
	switch v := f.Sys().(type) {
	case *syscall.Win32FileAttributeData:
		return v.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE) != 0
	default:
		return true
	}
}

var storage struct {
	sync.Mutex
	cancel context.CancelFunc
	data   []byte
	owner  string
}

func storeReport(r storageReport) {
	data, _ := json.Marshal(r)
	storage.Lock()
	storage.data = data
	if !r.Running {
		storage.cancel = nil
	}
	storage.Unlock()
}
func storageAPI(w http.ResponseWriter, r *http.Request, op string) {
	storageForSession(w, r, op, "")
}

// An empty owner identifies the desktop. A phone can only view or
// cancel the scan started by its own pairing.
func storageForSession(w http.ResponseWriter, r *http.Request, op, owner string) {
	if r.Header.Get("X-Pulse") != "1" || ((op == "scan" || op == "cancel") && r.Method != "POST") {
		http.Error(w, "Forbidden", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch op {
	case "drives":
		json.NewEncoder(w).Encode(availableDrives())
	case "scan":
		var request struct{ Drive string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128)).Decode(&request) != nil {
			http.Error(w, "Invalid drive", 400)
			return
		}
		for _, d := range availableDrives() {
			if request.Drive != d.Root {
				continue
			}
			storage.Lock()
			if storage.cancel != nil {
				storage.Unlock()
				http.Error(w, "Busy", 409)
				return
			}
			ctx, cancel := context.WithCancel(context.Background())
			storage.owner = owner
			storage.cancel = cancel
			storage.data, _ = json.Marshal(newReport(d.Root))
			storage.Unlock()
			go func() { defer cancel(); scanStorage(ctx, d.Root, skipStorage, storeReport) }()
			w.WriteHeader(202)
			return
		}
		http.Error(w, "Drive unavailable", 400)
	case "cancel":
		storage.Lock()
		if owner != "" && storage.owner != owner {
			storage.Unlock()
			http.Error(w, "Different scan", 409)
			return
		}
		if storage.cancel != nil {
			storage.cancel()
		}
		storage.Unlock()
		w.WriteHeader(204)
	case "storage":
		storage.Lock()
		data := storage.data
		if owner != "" && storage.owner != owner {
			data = nil
			if storage.cancel != nil {
				data = []byte(`{"Busy":true}`)
			}
		}
		storage.Unlock()
		if data == nil {
			data = []byte("null")
		}
		w.Write(data)
	}
}
