package main

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

//go:embed index.html
var page []byte

//go:embed brand.png
var logo []byte
var system = filepath.Join(os.Getenv("SystemRoot"), "System32")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var pdh = syscall.NewLazyDLL(filepath.Join(system, "pdh.dll"))
var iftable = syscall.NewLazyDLL(filepath.Join(system, "iphlpapi.dll")).NewProc("GetIfTable")

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func hidden(ctx context.Context, path string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, path, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func exists(path string) bool { f, e := os.Stat(path); return e == nil && !f.IsDir() }
func alert(s string) {
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Pulse"))), 16)
}
func counters() func(M) {
	var q uintptr
	pdh.NewProc("PdhOpenQueryW").Call(0, 0, uintptr(unsafe.Pointer(&q)))
	handles := map[string]uintptr{}
	paths := map[string]string{
		"cpu": `\Processor(_Total)\% Processor Time`, "freq": `\Processor Information(_Total)\Processor Frequency`,
		"read": `\PhysicalDisk(_Total)\Disk Read Bytes/sec`, "write": `\PhysicalDisk(_Total)\Disk Write Bytes/sec`,
		"busy": `\PhysicalDisk(_Total)\% Idle Time`, "readDelay": `\PhysicalDisk(_Total)\Avg. Disk sec/Read`,
		"writeDelay": `\PhysicalDisk(_Total)\Avg. Disk sec/Write`, "queue": `\PhysicalDisk(_Total)\Current Disk Queue Length`,
		"reads": `\PhysicalDisk(_Total)\Disk Reads/sec`, "writes": `\PhysicalDisk(_Total)\Disk Writes/sec`,
		"commit": `\Memory\Committed Bytes`, "commitLimit": `\Memory\Commit Limit`,
		"pagesIn": `\Memory\Pages Input/sec`, "cache": `\Memory\Cache Bytes`,
	}
	// Legacy Processor instances cover up to 64 logical processors.
	threads := min(64, int(windows.GetActiveProcessorCount(0xffff)))
	for i := 0; i < threads; i++ {
		paths[fmt.Sprintf("thread%d", i)] = fmt.Sprintf(`\Processor(%d)\%% Processor Time`, i)
	}
	for key, path := range paths {
		var h uintptr
		r, _, _ := pdh.NewProc("PdhAddEnglishCounterW").Call(q, uintptr(unsafe.Pointer(wide(path))), 0, uintptr(unsafe.Pointer(&h)))
		if r == 0 {
			handles[key] = h
		}
	}
	collect := pdh.NewProc("PdhCollectQueryData")
	collect.Call(q)
	return func(m M) {
		collect.Call(q)
		m["threads"] = threads
		for k, h := range handles {
			var v struct {
				Status, Pad uint32
				Value       float64
			}
			r, _, _ := pdh.NewProc("PdhGetFormattedCounterValue").Call(h, 0x8200, 0, uintptr(unsafe.Pointer(&v)))
			if r == 0 && v.Status <= 1 && !math.IsNaN(v.Value) && !math.IsInf(v.Value, 0) {
				if k == "busy" {
					v.Value = 100 - v.Value
				}
				if k == "cpu" || k == "busy" || strings.HasPrefix(k, "thread") {
					v.Value = min(100, max(0, v.Value))
				} else if v.Value < 0 {
					continue
				}
				m[k] = v.Value
			}
		}
		var info struct {
			Length, Load uint32
			Total, Free  uint64
			Other        [5]uint64
		}
		info.Length = uint32(unsafe.Sizeof(info))
		r, _, _ := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&info)))
		if r != 0 {
			m["ram"] = info.Total - info.Free
			m["memory"] = info.Total
		}
	}
}

func network() map[uint32]traffic {
	buf := make([]uint32, 262144)
	size := uint32(len(buf) * 4)
	v := map[uint32]traffic{}
	r, _, _ := iftable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0)
	if r != 0 {
		return v
	}
	for i := 0; i < int(buf[0]) && 1+(i+1)*215 <= len(buf); i++ {
		row := buf[1+i*215:]
		if (row[129] == 6 || row[129] == 71) && row[136] == 5 {
			idx := row[128]
			item := traffic{in: uint64(row[138]), out: uint64(row[144]), wifi: row[129] == 71, legacy: true}
			info := windows.MibIfRow2{InterfaceIndex: idx}
			if windows.GetIfEntry2Ex(windows.MibIfEntryNormal, &info) == nil {
				item = traffic{in: info.InOctets, out: info.OutOctets, id: info.InterfaceLuid, rx: info.ReceiveLinkSpeed, tx: info.TransmitLinkSpeed, wifi: row[129] == 71}
			}
			v[idx] = item
		}
	}
	return v
}
func nvidia(ctx context.Context) {
	path := filepath.Join(system, "nvidia-smi.exe")
	if !exists(path) {
		path = filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe")
	}
	if !exists(path) {
		return
	}
	const base = "--query-gpu=name,utilization.gpu,temperature.gpu,power.draw,clocks.current.graphics,memory.used,memory.total,pci.bus_id"
	const extra = ",fan.speed,clocks.current.memory,power.limit"
	queries := []string{base + extra + ",utilization.encoder,utilization.decoder", base + extra, base}
	level := 0
	for ctx.Err() == nil {
		c := hidden(ctx, path, queries[level], "--format=csv,noheader,nounits", "-i", "0", "-l", "1")
		pipe, e := c.StdoutPipe()
		if e != nil || c.Start() != nil {
			return
		}
		received := readGPU(pipe)
		c.Wait()
		if !received && level < len(queries)-1 {
			level++
			continue
		}
		time.Sleep(5 * time.Second)
	}
}

var lastGPU, extra, latest atomic.Value

type reading struct {
	when time.Time
	data M
}

func readGPU(r io.Reader) bool {
	received := false
	b := bufio.NewScanner(r)
	for b.Scan() {
		if g := gpu(b.Text()); len(g) > 0 {
			received = true
			lastGPU.Store(reading{time.Now(), g})
		}
	}
	return received
}
func lhm() {
	exe, _ := os.Executable()
	base := filepath.Dir(exe)
	var dir string
	var refresh time.Time
	client := http.Client{Timeout: 1200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		if len(freshCPU()) == 2 {
			time.Sleep(2 * time.Second)
			continue
		}
		if time.Now().After(refresh) {
			dir = monitorDirectory()
			refresh = time.Now().Add(12 * time.Second)
		}
		if m := recentLog([]string{dir, filepath.Join(base, "LibreHardwareMonitor"), base}, time.Now()); len(m) > 0 {
			m["sensorSource"] = "Local CSV"
			extra.Store(reading{time.Now(), m})
			time.Sleep(2 * time.Second)
			continue
		}
		resp, e := client.Get("http://127.0.0.1:8085/data.json")
		if e == nil {
			var root Node
			if json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&root) == nil {
				m := M{}
				sensors(root, m)
				if len(m) > 0 {
					m["sensorSource"] = "Local HTTP"
				}
				extra.Store(reading{time.Now(), m})
			}
			resp.Body.Close()
		}
		time.Sleep(3 * time.Second)
	}
}
func present(ctx context.Context, pm, session string, done chan struct{}) {
	defer close(done)
	if !exists(pm) {
		return
	}
	set := func(s string) { lock.Lock(); state = s; lock.Unlock() }
	args := []string{"--output_stdout", "--v1_metrics", "--no_track_gpu", "--no_track_input", "--session_name", session}
	// PresentMon supplies all presenting processes. Only known, foreground, followed or pinned
	// executables are admitted to the local frame history.
	c := hidden(ctx, pm, args...)
	var diagnostic diagnosticTail
	c.Stderr = &diagnostic
	p, e := c.StdoutPipe()
	if e == nil {
		e = c.Start()
	}
	if e != nil {
		set("PresentMon could not start · " + e.Error())
		return
	}
	set("Waiting for game frames")
	capture(p)
	_ = c.Wait()
	if ctx.Err() == nil {
		set(exitMessage(c.ProcessState.ExitCode(), diagnostic.text))
	}
}
func monitor() {
	model := cpuName()
	user := syscall.NewLazyDLL(filepath.Join(system, "user32.dll"))
	window := user.NewProc("GetForegroundWindow")
	owner := user.NewProc("GetWindowThreadProcessId")
	var service, driver string
	var nextStatus time.Time
	titles := newTitleLookup()

	read := counters()
	var transfers networkTotals
	prev := network()
	last := time.Now()
	tick := time.NewTicker(time.Second)
	for now := range tick.C {
		var pid uint32
		hwnd, _, _ := window.Call()
		if hwnd != 0 {
			owner.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		}
		updateForeground(pid)
		m := frames(now)
		target := followGames(m, pid, func(t gameTarget) bool {
			// Only take a process snapshot during a gap in presentation.
			exe := processNames()[t.pid()]
			return exe != "" && (strings.EqualFold(exe, t.name) || games[strings.ToLower(exe)] == t.name)
		})
		titles.apply(m["games"].(M))
		m["model"] = model
		read(m)
		cur := network()
		transfers.sample(prev, cur, now.Sub(last), m)
		prev = cur
		last = now
		for _, src := range []*atomic.Value{&lastGPU, &extra} {
			if v, ok := src.Load().(reading); ok && time.Since(v.when) < 7*time.Second {
				if src == &lastGPU && v.data["load"] != nil {
					m["gpuSampledAt"] = v.when.UnixMilli()
				}
				for k, x := range v.data {
					if k == "pci" {
						continue
					}
					m[k] = x
				}
			}
		}
		if now.After(nextStatus) {
			service = serviceState(cpuService)
			driver = serviceState("PawnIO")
			nextStatus = now.Add(3 * time.Second)
		}
		m["service"], m["driver"] = service, driver
		sample, _ := builtin.Load().(cpuSamples)
		if b := sample.fresh(time.Now()); len(b) > 0 {
			for k, x := range b {
				m[k] = x
			}
			if sample.service {
				m["sensorSource"] = "CPU service"
			} else if len(b) == 2 || m["sensorSource"] == nil {
				m["sensorSource"] = "Built-in"
			} else {
				m["sensorSource"] = "Built-in + fallback"
			}
		}
		m["cpuInfo"], _ = helperInfo.Load().(string)
		m["streamlabs"], _ = slLatest.Load().(slSample)
		sessions.tick(now, target.pid(), target.name, m)
		bench.tick(time.Now(), m)
		m["sampledAt"] = time.Now().UnixMilli()
		latest.Store(m)
	}
}
func launch(url string) bool {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		path := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		if exists(path) && exec.Command(path, "--app="+url).Start() == nil {
			return true
		}
	}
	return exec.Command(filepath.Join(system, "rundll32.exe"), "url.dll,FileProtocolHandler", url).Start() == nil
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--pulse-version" {
		fmt.Println(version)
		return
	}
	var arg string
	if len(os.Args) == 2 {
		arg = os.Args[1]
	}
	instance, primary := pulseInstance(arg)
	if !primary {
		return
	}
	if instance != 0 {
		defer windows.CloseHandle(instance)
	}
	bench.load()
	restorePinned()
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		alert(e.Error())
		return
	}
	var b [20]byte
	rand.Read(b[:])
	base := fmt.Sprintf("/%x/", b)
	host := ln.Addr().String()
	var seen atomic.Int64
	seen.Store(time.Now().Unix())
	quit := make(chan struct{}, 1)
	tray := newPulseTray(quit)
	defer tray.close()
	desktop := loadDesktop(tray)
	quiet := desktop.silentStartup(arg)
	desktop.keepAlive()
	phone := makePhone()
	url := "http://" + host + base
	server := http.Server{ReadHeaderTimeout: 3 * time.Second, IdleTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || !strings.HasPrefix(r.URL.Path, base) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		op := r.URL.Path[len(base):]
		if r.Method != "GET" && (r.Method != "POST" || r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Forbidden", 403)
			return
		}
		switch op {
		case "desktop":
			desktop.endpoint(w, r)
		case "mobile":
			phone.desktop(w, r)
		case "app-icon":
			serveAppIcon(w, r)
		case "brand.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(logo)
		case "shortcut":
			if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			if startMenu(true) != nil {
				http.Error(w, "Shortcut unavailable", 500)
				return
			}
			w.WriteHeader(204)
		case "service-install", "service-remove":
			serviceAPI(w, r, strings.TrimPrefix(op, "service-"))
		case "sensor-retry", "sensor-approve":
			if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			select {
			case restartSensor <- op == "sensor-approve":
				w.WriteHeader(204)
			default:
				http.Error(w, "Busy", 409)
			}
		case "storage", "drives", "scan", "cancel":
			storageAPI(w, r, op)
		case "close-app":
			requestClose(w, r)
		case "memory-apps":
			memoryHandler(w, r)
		case "sessions":
			sessions.serve(w, r)
		case "benchmark":
			if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			bench.serve(w, r)
		case "prefs":
			settings(w, r)
		case "check", "install", "progress":
			if r.Method != "POST" || r.Header.Get("X-Pulse") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			updates(w, r, op, quit)
		case "":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.ReplaceAll(string(page), "__VERSION__", version))
		case "data":
			seen.Store(time.Now().Unix())
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(latest.Load())
		case "quit":
			if r.Method == "POST" && r.Header.Get("Origin") == "http://"+host {
				w.WriteHeader(204)
				select {
				case quit <- struct{}{}:
				default:
				}
			}
		default:
			http.NotFound(w, r)
		}
	})}
	go server.Serve(ln)
	if !quiet && !launch(url) {
		phone.stop()
		alert("Could not open Edge or your default browser.")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path, _ := os.Executable()
	go startMenu(false)
	pm := filepath.Join(filepath.Dir(path), "PresentMon.exe")
	if !exists(pm) {
		pm = filepath.Join(filepath.Dir(path), "PulseCapture", "PresentMon.exe")
	}
	session := fmt.Sprintf("Pulse-%x", b[:6])
	done := make(chan struct{})
	go present(ctx, pm, session, done)
	go nvidia(ctx)
	sensorDone := make(chan struct{})
	go func() { defer close(sensorDone); manageSensors(ctx) }()
	go lhm()
	go watchStreamlabs(ctx)
	go monitor()
	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()
	var lastOpen time.Time
	open := func() {
		if time.Since(lastOpen) < 1500*time.Millisecond {
			return
		}
		lastOpen = time.Now()
		seen.Store(lastOpen.Unix())
		if !activatePulse() && !launch(url) {
			go alert("Could not open the Pulse dashboard.")
		}
	}
loop:
	for {
		select {
		case <-tray.open:
			open()
		case <-quit:
			break loop
		case <-ticker.C:
			if instance != 0 {
				if result, e := windows.WaitForSingleObject(instance, 0); e == nil && result == windows.WAIT_OBJECT_0 {
					open()
				}
			}
			if !desktop.keepAlive() && time.Now().Unix()-seen.Load() > 125 {
				break loop
			}
		}
	}
	server.Close()
	phone.stop()
	select {
	case <-done:
	default:
		stop, finish := context.WithTimeout(context.Background(), 3*time.Second)
		hidden(stop, pm, "--session_name", session, "--terminate_existing_session").Run()
		finish()
	}
	cancel()
	select {
	case <-sensorDone:
	case <-time.After(4 * time.Second):
	}
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

func cpuName() string {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, wide(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`), 0, syscall.KEY_QUERY_VALUE, &key) != nil {
		return "Processor"
	}
	defer syscall.RegCloseKey(key)
	var buf [512]uint16
	size := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(key, wide("ProcessorNameString"), nil, nil, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil {
		return "Processor"
	}
	return strings.TrimSpace(syscall.UTF16ToString(buf[:]))
}

// Query only the installation directory of LibreHardwareMonitor.
func monitorDirectory() string {
	snap, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return ""
	}
	defer syscall.CloseHandle(snap)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(snap, &p); e == nil; e = syscall.Process32Next(snap, &p) {
		if !strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), "LibreHardwareMonitor.exe") {
			continue
		}
		h, err := syscall.OpenProcess(0x1000, false, p.ProcessID)
		if err != nil {
			continue
		}
		var buf [32768]uint16
		n := uint32(len(buf))
		ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
		syscall.CloseHandle(h)
		if ok != 0 {
			path := syscall.UTF16ToString(buf[:n])
			if len(path) > 2 && path[1] == ':' && strings.EqualFold(filepath.Base(path), "LibreHardwareMonitor.exe") {
				return filepath.Dir(path)
			}
		}
	}
	return ""
}
