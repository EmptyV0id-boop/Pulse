package main

import (
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The DXGI adapter description is used solely to match the GPU in the header.
// If two adapters have the same name there is no reliable match.
type adapterDesc struct {
	Name                                [128]uint16
	Vendor, Device, Subsystem, Revision uint32
	Dedicated, System, Shared           uintptr
	Luid                                uint64
}
type dxgiObject struct{ methods *[16]uintptr }

func (o *dxgiObject) release()                  { syscall.SyscallN(o.methods[2], uintptr(unsafe.Pointer(o))) }
func matchGPU(model string) (adapterDesc, bool) { return identifyGPU(model, 0) }
func identifyGPU(model string, capacity int64) (adapterDesc, bool) {
	var only adapterDesc
	count := 0
	var match adapterDesc
	var factory *dxgiObject
	iid := windows.GUID{Data1: 0x7b7166ec, Data2: 0x21c7, Data3: 0x44ae, Data4: [8]byte{0xb2, 0x1a, 0xc9, 0xae, 0x32, 0x1a, 0xe3, 0x69}}
	create := windows.NewLazySystemDLL("dxgi.dll").NewProc("CreateDXGIFactory")
	if create.Find() != nil {
		return match, false
	}
	hr, _, _ := create.Call(uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&factory)))
	if uint32(hr) != 0 || factory == nil {
		return match, false
	}
	defer factory.release()
	for i := uintptr(0); i < 64; i++ {
		var adapter *dxgiObject
		hr, _, _ = syscall.SyscallN(factory.methods[7], uintptr(unsafe.Pointer(factory)), i, uintptr(unsafe.Pointer(&adapter)))
		if uint32(hr) != 0 || adapter == nil {
			break
		}
		var d adapterDesc
		hr, _, _ = syscall.SyscallN(adapter.methods[8], uintptr(unsafe.Pointer(adapter)), uintptr(unsafe.Pointer(&d)))
		adapter.release()
		if uint32(hr) == 0 && d.Vendor == 0x10de {
			count++
			only = d
		}
		if uint32(hr) == 0 && d.Vendor == 0x10de && strings.EqualFold(strings.TrimSpace(windows.UTF16ToString(d.Name[:])), strings.TrimSpace(model)) {
			if match.Luid != 0 {
				return adapterDesc{}, false
			}
			match = d
		}
	}
	// Driver labels can differ. Require a unique NVIDIA adapter and matching memory.
	if match.Luid == 0 && count == 1 && capacity > 0 && int64(only.Dedicated) >= capacity*95/100 && int64(only.Dedicated) <= capacity*105/100 {
		match = only
	}
	return match, match.Luid != 0
}

type videoInfo struct {
	Process                               windows.Handle
	Adapter, Group                        uint32
	Budget, Usage, Reservation, Available uint64
	Index                                 uint32
}

var graphics = windows.NewLazySystemDLL("gdi32.dll")
var openGPU = graphics.NewProc("D3DKMTOpenAdapterFromLuid")
var closeGPU = graphics.NewProc("D3DKMTCloseAdapter")
var queryGPU = graphics.NewProc("D3DKMTQueryVideoMemoryInfo")

func gpuApps(pids map[uint32]string, titles map[string]string, local, dedicated []memoryCounter) vramResult {
	sample, ok := lastGPU.Load().(reading)
	if !ok || time.Since(sample.when) > 6*time.Second {
		return vramResult{reason: "Waiting for fresh NVIDIA memory totals."}
	}
	model, _ := sample.data["gpu"].(string)
	total, _ := sample.data["total"].(float64)
	used, _ := sample.data["vram"].(float64)
	if model == "" || total <= 0 || used <= 0 || used > total {
		return vramResult{reason: "NVIDIA has not reported usable VRAM totals yet."}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pci, _ := sample.data["pci"].(string)
	devices := windowsDevices()
	desc := adapterDesc{Luid: pciMatch(pci, devices)}
	if desc.Luid == 0 {
		desc, _ = identifyGPU(model, int64(total*1048576))
	}
	if desc.Luid == 0 {
		return vramResult{reason: "No unique GPU match. Windows adapters " + strconv.Itoa(len(devices)) + " · PCI address available " + strconv.FormatBool(parsePCI(pci) != (pciAddress{})) + " · process samples " + strconv.Itoa(len(local)+len(dedicated))}
	}
	direct := directVRAM(desc, pids)
	return selectVRAM(direct, local, dedicated, desc.Luid, pids, titles, int64(total*1048576), int64(used*1048576))
}
func directVRAM(desc adapterDesc, pids map[uint32]string) []memoryCounter {
	if openGPU.Find() != nil || closeGPU.Find() != nil || queryGPU.Find() != nil {
		return nil
	}
	open := struct {
		Luid   uint64
		Handle uint32
	}{Luid: desc.Luid}
	status, _, _ := openGPU.Call(uintptr(unsafe.Pointer(&open)))
	if uint32(status) != 0 || open.Handle == 0 {
		return nil
	}
	defer closeGPU.Call(uintptr(unsafe.Pointer(&open.Handle)))
	var values []memoryCounter
	for pid := range pids {
		if pid == 0 {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, pid)
		if err != nil {
			continue
		}
		info := videoInfo{Adapter: open.Handle, Process: h}
		status, _, _ = queryGPU.Call(uintptr(unsafe.Pointer(&info)))
		windows.CloseHandle(h)
		if uint32(status) == 0 && info.Usage > 0 && info.Usage < 1<<60 {
			values = append(values, memoryCounter{"pid_" + strconv.Itoa(int(pid)) + "_", int64(info.Usage)})
		}
	}
	return values
}
