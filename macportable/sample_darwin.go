package main

import (
	"github.com/ebitengine/purego"
	"os"
	"strings"
	"syscall"
	"time"
)

type link struct {
	Next      *link
	Name      *byte
	Flags     uint32
	Addr      *[2]byte
	Mask, Dst uintptr
	Data      *syscall.IfData
}

var host uint32
var stats, vm func(uint32, int32, *uint32, *uint32) int32
var procUsage func(int32, int32, *[64]uint64) int32
var getLinks func(**link) int32
var freeLinks func(*link)
var match func(string) uintptr
var services func(uint32, uintptr, *uint32) int32
var next func(uint32) uint32
var release func(uint32) int32
var property func(uint32, id, uintptr, uint32) id

func setup() {
	lib, e := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if e != nil {
		panic(e)
	}
	var self func() uint32
	for name, f := range map[string]any{"mach_host_self": &self, "host_statistics": &stats, "host_statistics64": &vm, "proc_pid_rusage": &procUsage, "getifaddrs": &getLinks, "freeifaddrs": &freeLinks} {
		purego.RegisterLibFunc(f, lib, name)
	}
	host = self()
	io := load("IOKit")
	setupSMC(lib, io)
	for name, f := range map[string]any{"IOServiceMatching": &match, "IOServiceGetMatchingServices": &services, "IOIteratorNext": &next, "IOObjectRelease": &release, "IORegistryEntryCreateCFProperty": &property} {
		purego.RegisterLibFunc(f, io, name)
	}
}
func counters(service, key string, fields ...string) []int64 {
	out := make([]int64, len(fields))
	for i := range out {
		out[i] = -1
	}
	var iter uint32
	m := match(service)
	if m == 0 || services(0, m, &iter) != 0 {
		return out
	}
	defer release(iter)
	for dev := next(iter); dev != 0; dev = next(iter) {
		d := property(dev, str(key), 0, 0)
		release(dev)
		if d == 0 {
			continue
		}
		if send(d, "isKindOfClass:", class("NSDictionary")) != 0 {
			for i, k := range fields {
				n := send(d, "objectForKey:", str(k))
				if n != 0 && send(n, "isKindOfClass:", class("NSNumber")) != 0 {
					v := int64(send(n, "longLongValue"))
					if service == "IOAccelerator" {
						if v >= 0 && v <= 100 {
							out[i] = max(out[i], v)
						}
					} else if v >= 0 {
						out[i] = max(0, out[i]) + v
					}
				}
			}
		}
		send(d, "release")
	}
	return out
}
func network() (int64, int64) {
	var head *link
	if getLinks(&head) != 0 {
		return -1, -1
	}
	defer freeLinks(head)
	var a, b int64 = -1, -1
	for i := head; i != nil; i = i.Next {
		if i.Addr == nil || i.Addr[1] != syscall.AF_LINK || i.Flags&1 == 0 || i.Data == nil || i.Name == nil {
			continue
		}
		name := text(send(class("NSString"), "stringWithUTF8String:", i.Name))
		if strings.HasPrefix(name, "en") {
			a = max(a, 0) + int64(i.Data.Ibytes)
			b = max(b, 0) + int64(i.Data.Obytes)
		}
	}
	return a, b
}

var before time.Time
var prev [4]int64
var ticks [4]uint32

func sample() map[string]any {
	now := time.Now()
	dt := now.Sub(before).Seconds()
	before = now
	info := send(class("NSProcessInfo"), "processInfo")
	out := map[string]any{"total": uint64(send(info, "physicalMemory")), "cores": int(send(info, "activeProcessorCount")), "thermal": int(send(info, "thermalState"))}
	out["extra"] = extras()
	front := send(send(class("NSWorkspace"), "sharedWorkspace"), "frontmostApplication")
	out["focus"] = text(send(front, "localizedName"))
	var t [4]uint32
	count := uint32(4)
	if stats(host, 3, &t[0], &count) == 0 {
		busy := (t[0] - ticks[0]) + (t[1] - ticks[1]) + (t[3] - ticks[3])
		all := busy + (t[2] - ticks[2])
		if all > 0 && dt < 6 {
			out["cpu"] = 100 * float64(busy) / float64(all)
		}
		ticks = t
	}
	// HOST_VM_INFO64 revision 1, indexed in 32-bit Mach words.
	var v [64]uint32
	count = uint32(len(v))
	if vm(host, 4, &v[0], &count) == 0 && count >= 36 {
		page := uint64(os.Getpagesize())
		out["compressed"] = uint64(v[32]) * page
		out["memory"] = uint64(v[3]+v[32]+v[35]-min(v[22], v[35])) * page
	}
	gpu := counters("IOAccelerator", "PerformanceStatistics", "Device Utilization %")[0]
	if gpu >= 0 {
		out["gpu"] = gpu
	}
	disk := counters("IOBlockStorageDriver", "Statistics", "Bytes (Read)", "Bytes (Write)")
	a, b := network()
	for i, val := range []int64{a, b, disk[0], disk[1]} {
		if dt > 0 && dt < 6 && prev[i] >= 0 && val >= prev[i] {
			out[[]string{"down", "up", "read", "write"}[i]] = float64(val-prev[i]) / dt
		}
		prev[i] = val
	}
	return out
}
