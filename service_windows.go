package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed sensor/PulseSensorSetup.exe
var setupImage []byte

const cpuService = "PulseCpuSensors"

var configuring atomic.Bool
var openMapping = kernel.NewProc("OpenFileMappingW")
var copyMapping = kernel.NewProc("RtlMoveMemory")

func serviceState(name string) string {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "Unknown"
	}
	defer windows.CloseServiceHandle(scm)
	h, err := windows.OpenService(scm, wide(name), windows.SERVICE_QUERY_STATUS)
	if err == windows.ERROR_SERVICE_DOES_NOT_EXIST {
		return "Not installed"
	}
	if err != nil {
		return "Unknown"
	}
	defer windows.CloseServiceHandle(h)
	var s windows.SERVICE_STATUS
	if windows.QueryServiceStatus(h, &s) != nil {
		return "Unknown"
	}
	switch s.CurrentState {
	case windows.SERVICE_RUNNING:
		return "Running"
	case windows.SERVICE_STOPPED:
		return "Stopped"
	case windows.SERVICE_START_PENDING:
		return "Starting"
	case windows.SERVICE_STOP_PENDING:
		return "Stopping"
	}
	return "Paused"
}

// The dashboard opens only a read-only view and validates the publication
// timestamp again after copying. No commands or handles flow back to the service.
func serviceSample() (time.Time, M) {
	h, _, _ := openMapping.Call(windows.FILE_MAP_READ, 0, uintptr(unsafe.Pointer(wide(`Global\PulseCpuSensors.v1`))))
	if h == 0 {
		return time.Time{}, nil
	}
	defer windows.CloseHandle(windows.Handle(h))
	addr, err := windows.MapViewOfFile(windows.Handle(h), windows.FILE_MAP_READ, 0, 0, 128)
	if err != nil {
		return time.Time{}, nil
	}
	defer windows.UnmapViewOfFile(addr)
	var data [128]byte
	var stamp uint64
	copyMapping.Call(uintptr(unsafe.Pointer(&stamp)), addr, 8)
	copyMapping.Call(uintptr(unsafe.Pointer(&data[0])), addr, 128)
	var end uint64
	copyMapping.Call(uintptr(unsafe.Pointer(&end)), addr, 8)
	if stamp != end || stamp == 0 || stamp != binary.LittleEndian.Uint64(data[:8]) {
		return time.Time{}, nil
	}
	ft := windows.Filetime{LowDateTime: uint32(stamp), HighDateTime: uint32(stamp >> 32)}
	when := time.Unix(0, ft.Nanoseconds())
	if age := time.Since(when); age < -time.Second || age >= 6*time.Second {
		return time.Time{}, nil
	}
	line, _, ok := bytes.Cut(data[8:], []byte{0})
	if !ok {
		return time.Time{}, nil
	}
	return when, parseCPU(string(line))
}

func cpuSession(ctx context.Context, ask bool) {
	if ask {
		helperSession(ctx, true)
		return
	}
	state := serviceState(cpuService)
	if state != "Running" && state != "Starting" {
		helperSession(ctx, false)
		return
	}
	helperInfo.Store("Connecting to the CPU service…")
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var samples cpuSamples
	samples.service = true
	missing := 0
	for {
		when, m := serviceSample()
		if m != nil {
			missing = 0
			samples.add(when, m)
			builtin.Store(samples)
			switch len(m) {
			case 2:
				helperInfo.Store("CPU service connected. Temperature and power available.")
			case 1:
				helperInfo.Store("CPU service connected. Only one reading is available.")
			case 0:
				helperInfo.Store("CPU service connected. No readings yet. Check PawnIO status.")
			}
		} else {
			missing++
			if missing >= 7 {
				if serviceState(cpuService) == "Stopped" || serviceState(cpuService) == "Not installed" {
					helperSession(ctx, false)
					return
				}
				helperInfo.Store("Waiting for fresh data from the CPU service…")
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func changeService(ctx context.Context, op string) string {
	if op != "install" && op != "remove" {
		return "Unknown operation."
	}
	dir, err := os.MkdirTemp("", "PulseSetup-")
	if err != nil {
		return "Could not create setup folder."
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "PulseSensorSetup.exe")
	if os.WriteFile(path, setupImage, 0700) != nil {
		return "Could not prepare setup."
	}
	cmd := hidden(ctx, path, "prompt-"+op)
	cmd.Dir = system
	if err = cmd.Run(); err != nil {
		if ex, ok := err.(*exec.ExitError); ok {
			switch ex.ExitCode() {
			case 3:
				return "Windows approval canceled."
			case 6:
				return "The installation path or service name conflicts with another installation. Pulse left it untouched."
			case 7:
				return "The service could not start. Setup attempted to roll back the installation."
			}
		}
		return "Setup failed. Check Windows permissions and service status."
	}
	select {
	case restartSensor <- false:
	default:
	}
	return ""
}

func serviceAPI(w http.ResponseWriter, r *http.Request, op string) {
	if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
		http.Error(w, "Forbidden", 403)
		return
	}
	if !configuring.CompareAndSwap(false, true) {
		http.Error(w, "Setup already running", 409)
		return
	}
	defer configuring.Store(false)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	msg := changeService(ctx, op)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(M{"error": msg, "service": serviceState(cpuService), "driver": serviceState("PawnIO")})
}
