package main

import (
	"encoding/binary"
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

var processorInfo func(uint32, int32, *uint32, *uintptr, *uint32) int32
var deallocate func(uint32, uintptr, uintptr) int32
var copyTicks func(*uint32, uintptr, uintptr) uintptr
var lastTicks []uint32

func coreTicks() []uint32 {
	if task == 0 || processorInfo == nil || deallocate == nil || copyTicks == nil {
		return nil
	}
	var cpus, words uint32
	var addr uintptr
	if processorInfo(host, 2, &cpus, &addr, &words) != 0 || addr == 0 {
		return nil
	}
	defer deallocate(task, addr, uintptr(words)*4)
	if cpus == 0 || cpus > 256 || words != 4*cpus {
		return nil
	}
	ticks := make([]uint32, words)
	copyTicks(&ticks[0], addr, uintptr(words)*4)
	return ticks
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
	for name, f := range map[string]any{"host_processor_info": &processorInfo, "vm_deallocate": &deallocate, "memcpy": &copyTicks} {
		if p, err := purego.Dlsym(lib, name); err == nil && p != 0 {
			purego.RegisterFunc(f, p)
		}
	}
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
func network() map[string]octets {
	var head *link
	if getLinks(&head) != 0 {
		return nil
	}
	defer freeLinks(head)
	rows := map[string]octets{}
	for i := head; i != nil; i = i.Next {
		if i.Addr == nil || i.Addr[1] != syscall.AF_LINK || i.Flags&1 == 0 || i.Data == nil || i.Name == nil {
			continue
		}
		name := text(send(class("NSString"), "stringWithUTF8String:", i.Name))
		if strings.HasPrefix(name, "en") {
			rows[name] = octets{i.Data.Ibytes, i.Data.Obytes}
		}
	}
	return rows
}

var before time.Time
var prev []int64
var netLog trafficLog
var ticks [4]uint32

func sample() map[string]any {
	now := time.Now()
	dt := now.Sub(before).Seconds()
	before = now
	info := send(class("NSProcessInfo"), "processInfo")
	out := map[string]any{"total": uint64(send(info, "physicalMemory")), "cores": int(send(info, "activeProcessorCount")), "thermal": int(send(info, "thermalState"))}
	out["extra"] = extras()
	out["streamlabs"] = slLatest.Load()
	cores := coreTicks()
	if dt > 0 && dt < 6 {
		out["loads"] = corePercent(lastTicks, cores)
	}
	lastTicks = cores
	if raw, err := syscall.Sysctl("vm.swapusage"); err == nil && len(raw) >= 24 {
		out["swap"] = binary.LittleEndian.Uint64([]byte(raw[16:24]))
	}
	front := send(send(class("NSWorkspace"), "sharedWorkspace"), "frontmostApplication")
	out["focus"] = text(send(front, "localizedName"))
	var t [4]uint32
	count := uint32(4)
	if stats(host, 3, &t[0], &count) == 0 {
		busy := (t[0] - ticks[0]) + (t[1] - ticks[1]) + (t[3] - ticks[3])
		all := busy + (t[2] - ticks[2])
		if all > 0 && dt < 6 {
			out["cpu"] = 100 * float64(busy) / float64(all)
			out["user"] = 100 * float64((t[0]-ticks[0])+(t[3]-ticks[3])) / float64(all)
			out["system"] = 100 * float64(t[1]-ticks[1]) / float64(all)
		}
		ticks = t
	}
	// HOST_VM_INFO64 revision 1, indexed in 32-bit Mach words.
	var v [64]uint32
	count = uint32(len(v))
	if vm(host, 4, &v[0], &count) == 0 && count >= 36 {
		page := uint64(os.Getpagesize())
		out["compressed"] = uint64(v[32]) * page
		out["wired"] = uint64(v[3]) * page
		out["memory"] = uint64(v[3]+v[32]+v[35]-min(v[22], v[35])) * page
	}
	gpu := counters("IOAccelerator", "PerformanceStatistics", "Device Utilization %", "Renderer Utilization %", "Tiler Utilization %")
	for i, k := range []string{"gpu", "renderer", "tiler"} {
		if gpu[i] >= 0 {
			out[k] = gpu[i]
		}
	}
	disk := counters("IOBlockStorageDriver", "Statistics", "Bytes (Read)", "Bytes (Write)", "Operations (Read)", "Operations (Write)", "Total Time (Read)", "Total Time (Write)")
	diskRates(prev, disk, dt, out)
	prev = disk
	netLog.observe(network(), dt, out)
	return out
}

// Use model properties only. Do not send disk identifiers or volume names.
func macDiskModels() []M {
	var iter uint32
	m := match("IOBlockStorageDevice")
	if m == 0 || services(0, m, &iter) != 0 {
		return nil
	}
	defer release(iter)
	var drives []M
	for dev := next(iter); dev != 0; dev = next(iter) {
		dict := property(dev, str("Device Characteristics"), 0, 0)
		release(dev)
		if dict == 0 {
			continue
		}
		if send(dict, "isKindOfClass:", class("NSDictionary")) != 0 {
			model := send(dict, "objectForKey:", str("Product Name"))
			if model != 0 && send(model, "isKindOfClass:", class("NSString")) != 0 {
				if name := strings.TrimSpace(text(model)); name != "" {
					drives = append(drives, M{"Model": name})
				}
			}
		}
		send(dict, "release")
	}
	return drives
}
