package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type M = map[string]any
type appMemory struct {
	Name      string
	Bytes     int64
	Processes int
}

//go:embed brand.png
var brand []byte

//go:embed mobile-180.png
var touch []byte

//go:embed mobile-512.png
var launcher []byte

type reading struct {
	at   time.Time
	data M
}

var snapshot atomic.Pointer[reading]
var topApps atomic.Pointer[reading]
var appsUntil atomic.Int64

func macStats(s M) M {
	m := M{"mac": true, "load": s["gpu"], "ram": s["memory"], "memory": s["total"], "sl": s["streamlabs"]}
	for _, k := range strings.Fields("thermal cpu user system loads renderer tiler compressed wired swap read write reads writes readMS writeMS received sent") {
		m[k] = s[k]
	}
	for _, k := range []string{"down", "up"} {
		if v, ok := s[k].(float64); ok {
			m[k] = v / 125000
		}
	}
	e, _ := s["extra"].(M)
	m["ct"], m["gt"] = e["cpuTemp"], e["gpuTemp"]
	for _, k := range strings.Fields("fan0 fan1 fan2 fan3 lowPower") {
		m[k] = e[k]
	}
	b, _ := e["battery"].(M)
	for _, k := range strings.Fields("level health cycles state temp watts") {
		m["battery"+k] = b[k]
	}
	return m
}
func freshReading(ptr *atomic.Pointer[reading]) M {
	if x := ptr.Load(); x != nil && time.Since(x.at) < 6*time.Second {
		return x.data
	}
	return nil
}
func macApps() M {
	appsUntil.Store(time.Now().Unix() + 5)
	for i := 0; i < 24; i++ {
		if m := freshReading(&topApps); m != nil {
			return m
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

// A phone never supplies a filesystem path. A folder grant is scoped to
// the current pairing, expires on quit, and is independent of desktop scans.
type sharedFolder struct {
	sync.Mutex
	root, owner string
	stop        context.CancelFunc
	report      []byte
	serial      int
}

var folder sharedFolder

func (f *sharedFolder) grant(path, owner string) {
	f.Lock()
	defer f.Unlock()
	if f.stop != nil {
		f.stop()
	}
	f.serial++
	f.stop = nil
	f.root = path
	f.owner = owner
	f.report = nil
}
func (f *sharedFolder) serve(w http.ResponseWriter, r *http.Request, op, owner string) {
	var input struct{ Drive string }
	if op == "scan" && json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&input) != nil {
		w.WriteHeader(400)
		return
	}
	f.Lock()
	defer f.Unlock()
	w.Header().Set("Content-Type", "application/json")
	valid := f.root != "" && owner != "" && f.owner == owner
	switch op {
	case "drives":
		drives := []M{}
		if valid {
			drives = append(drives, M{"Root": "Shared folder", "Folder": filepath.Base(f.root)})
		}
		json.NewEncoder(w).Encode(drives)
	case "cancel":
		if valid && f.stop != nil {
			f.stop()
		}
		w.WriteHeader(204)
	case "storage":
		if valid && f.report != nil {
			w.Write(f.report)
		} else {
			w.Write([]byte("null"))
		}
	case "scan":
		if !valid || input.Drive != "Shared folder" {
			w.WriteHeader(400)
			return
		}
		if f.stop != nil {
			w.WriteHeader(409)
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		f.stop = cancel
		f.report, _ = json.Marshal(newReport(input.Drive))
		root, serial := f.root, f.serial
		go func() {
			defer cancel()
			scanStorage(ctx, root, func(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }, func(s storageReport) {
				s.Drive = "Shared folder"
				paths := map[string][]folderSize{}
				for key, list := range s.Folders {
					for _, v := range list {
						v.Path = filepath.Base(root) + strings.TrimPrefix(v.Path, root)
						paths[key] = append(paths[key], v)
					}
				}
				s.Folders = paths
				data, _ := json.Marshal(s)
				f.Lock()
				defer f.Unlock()
				if f.serial == serial {
					f.report = data
					if !s.Running {
						f.stop = nil
					}
				}
			})
		}()
		w.WriteHeader(202)
	}
}
