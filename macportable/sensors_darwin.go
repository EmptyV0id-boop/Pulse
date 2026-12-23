package main

import (
	"encoding/binary"
	"fmt"
	"github.com/ebitengine/purego"
	"time"
)

var task uint32
var ioOpen func(uint32, uint32, uint32, *uint32) int32
var ioClose func(uint32) int32
var callSMC func(uint32, uint32, *smcPacket, uintptr, *smcPacket, *uintptr) int32

func setupSMC(lib, io uintptr) {
	addr, err := purego.Dlsym(lib, "mach_task_self_")
	if err != nil || addr == 0 {
		return
	}
	var copyWord func(*uint32, uintptr, uintptr) uintptr
	for name, f := range map[string]any{"memcpy": &copyWord, "IOServiceOpen": &ioOpen, "IOServiceClose": &ioClose, "IOConnectCallStructMethod": &callSMC} {
		handle := io
		if name == "memcpy" {
			handle = lib
		}
		p, e := purego.Dlsym(handle, name)
		if e != nil || p == 0 {
			return
		}
		purego.RegisterFunc(f, p)
	}
	copyWord(&task, addr, 4)
}
func device(name string) uint32 {
	var it uint32
	m := match(name)
	if m == 0 || services(0, m, &it) != 0 {
		return 0
	}
	defer release(it)
	return next(it)
}
func power() map[string]any {
	d := device("AppleSmartBattery")
	if d == 0 {
		return nil
	}
	defer release(d)
	raw := map[string]int64{}
	for _, key := range []string{"CurrentCapacity", "MaxCapacity", "AppleRawMaxCapacity", "AppleRawCurrentCapacity", "NominalChargeCapacity", "DesignCapacity", "CycleCount", "Temperature", "Voltage", "InstantAmperage", "Amperage", "ExternalConnected", "IsCharging", "FullyCharged"} {
		n := property(d, str(key), 0, 0)
		if n == 0 {
			continue
		}
		if send(n, "isKindOfClass:", class("NSNumber")) != 0 {
			raw[key] = int64(send(n, "longLongValue"))
		}
		send(n, "release")
	}
	return battery(raw)
}

// Only key metadata (9) and reads (5). No fan control or sensor writes.
func readSMC(conn uint32, key string) (float64, bool) {
	var in, out smcPacket
	binary.LittleEndian.PutUint32(in[:4], binary.BigEndian.Uint32([]byte(key)))
	in[42] = 9
	size := uintptr(80)
	if callSMC(conn, 2, &in, 80, &out, &size) != 0 || size < 43 || out[40] != 0 {
		return 0, false
	}
	n := binary.LittleEndian.Uint32(out[28:])
	kind := binary.LittleEndian.Uint32(out[32:])
	if n == 0 || n > 32 {
		return 0, false
	}
	copy(in[28:40], out[28:40])
	in[42] = 5
	size = 80
	out = smcPacket{}
	if callSMC(conn, 2, &in, 80, &out, &size) != 0 || size < 48+uintptr(n) || out[40] != 0 {
		return 0, false
	}
	return decodeSMC(kind, out[48:])
}

var groups = map[string][]string{"cpuTemp": {}, "gpuTemp": {}}
var probeAt time.Time

func cooling(out map[string]any) {
	if task == 0 {
		return
	}
	dev := device("AppleSMC")
	if dev == 0 {
		return
	}
	defer release(dev)
	var conn uint32
	if ioOpen(dev, task, 0, &conn) != 0 || conn == 0 {
		return
	}
	defer ioClose(conn)
	count := 2
	if n, ok := readSMC(conn, "FNum"); ok && n >= 0 && n <= 4 {
		count = int(n)
		out["fanCount"] = count
	}
	for i := 0; i < count; i++ {
		if v, ok := readSMC(conn, fmt.Sprintf("F%dAc", i)); ok && v >= 0 && v < 15000 {
			out[fmt.Sprintf("fan%d", i)] = v
		}
	}
	// Probe silicon temperature families periodically, then poll available keys only.
	if time.Now().After(probeAt) {
		probeAt = time.Now().Add(2 * time.Minute)
		groups["cpuTemp"] = nil
		groups["gpuTemp"] = nil
		for prefix, suffixes := range map[string]string{"Tp0": "123456789ABCDEFGHIKLMNOPQRSTUVWXZabcdefghijklmnoz", "Tp1": "0EFGQRS", "Te0": "1456GIHKLMPQRSTU", "Tg0": "123456789ABCDEFGHIJKLMNPRSTUVWXYZabcdefghijklmno", "Tg1": "0123456789ABCD"} {
			group := "cpuTemp"
			if prefix[1] == 'g' {
				group = "gpuTemp"
			}
			for _, suffix := range suffixes {
				key := prefix + string(suffix)
				if v, ok := readSMC(conn, key); ok && v >= 0 && v <= 125 {
					groups[group] = append(groups[group], key)
				}
			}
		}
	}
	for field, keys := range groups {
		var values []float64
		for _, key := range keys {
			if v, ok := readSMC(conn, key); ok {
				values = append(values, v)
			}
		}
		if v, ok := meanTemp(values); ok {
			out[field] = v
		}
	}
}

// Keep SMC enumeration off the main AppKit thread. Publish only complete samples.
var sensorsAt time.Time
var lastSensors map[string]any
var coolingJob chan map[string]any

func extras() map[string]any {
	select {
	case data := <-coolingJob:
		coolingJob = nil
		for key, n := range data {
			lastSensors[key] = n
		}
	default:
	}
	if time.Now().After(sensorsAt) {
		sensorsAt = time.Now().Add(2 * time.Second)
		fresh := map[string]any{"battery": power()}
		info := send(class("NSProcessInfo"), "processInfo")
		if send(info, "respondsToSelector:", sel("isLowPowerModeEnabled")) != 0 {
			fresh["lowPower"] = send(info, "isLowPowerModeEnabled") != 0
		}
		if coolingJob == nil {
			for k, v := range lastSensors {
				if k != "battery" && k != "lowPower" {
					fresh[k] = v
				}
			}
			coolingJob = make(chan map[string]any, 1)
			go func(done chan map[string]any) {
				values := map[string]any{}
				cooling(values)
				done <- values
			}(coolingJob)
		}
		lastSensors = fresh
	}
	return lastSensors
}
