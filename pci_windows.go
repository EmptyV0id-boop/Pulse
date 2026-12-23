package main

import "unsafe"

var enumGPU = graphics.NewProc("D3DKMTEnumAdapters2")
var adapterInfoGPU = graphics.NewProc("D3DKMTQueryAdapterInfo")

// The SDK's LUID is two 32-bit words aligned to four bytes.
type kmtAdapter struct{ Handle, Low, High, Sources, Preferred uint32 }
type kmtList struct {
	Count uint32
	Items *kmtAdapter
}
type kmtRequest struct {
	Handle, Kind uint32
	Data         unsafe.Pointer
	Size         uint32
}

func kmtRead(handle, kind uint32, data unsafe.Pointer, size uintptr) bool {
	q := kmtRequest{handle, kind, data, uint32(size)}
	rc, _, _ := adapterInfoGPU.Call(uintptr(unsafe.Pointer(&q)))
	return uint32(rc) == 0
}

func windowsDevices() []gpuIdentity {
	if enumGPU.Find() != nil || adapterInfoGPU.Find() != nil || closeGPU.Find() != nil {
		return nil
	}
	var items [64]kmtAdapter
	list := kmtList{uint32(len(items)), &items[0]}
	rc, _, _ := enumGPU.Call(uintptr(unsafe.Pointer(&list)))
	if uint32(rc) != 0 {
		return nil
	}
	var devices []gpuIdentity
	for i := uint32(0); i < list.Count && i < uint32(len(items)); i++ {
		a := &items[i]
		if a.Handle == 0 {
			continue
		}
		d := gpuIdentity{luid: uint64(a.High)<<32 | uint64(a.Low)}
		var address pciAddress
		// KMTQAITYPE_ADAPTERADDRESS, followed by the render-only variant.
		if kmtRead(a.Handle, 6, unsafe.Pointer(&address), unsafe.Sizeof(address)) || kmtRead(a.Handle, 53, unsafe.Pointer(&address), unsafe.Sizeof(address)) {
			d.address = address
		}
		var ids [7]uint32 // D3DKMT_QUERY_DEVICE_IDS, physical index zero
		if kmtRead(a.Handle, 31, unsafe.Pointer(&ids), unsafe.Sizeof(ids)) {
			d.vendor = ids[1]
		}
		closeGPU.Call(uintptr(unsafe.Pointer(&a.Handle)))
		devices = append(devices, d)
	}
	return devices
}
