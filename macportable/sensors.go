package main

import (
	"encoding/binary"
	"math"
)

func battery(raw map[string]int64) map[string]any {
	b := map[string]any{}
	if len(raw) == 0 {
		return b
	}
	if n, ok := raw["CurrentCapacity"]; ok && n >= 0 && n <= 100 && raw["MaxCapacity"] == 100 {
		b["level"] = n
	} else if v, ok := raw["AppleRawCurrentCapacity"]; ok && raw["AppleRawMaxCapacity"] > 0 && v >= 0 {
		b["level"] = min(int64(100), (100*v+raw["AppleRawMaxCapacity"]/2)/raw["AppleRawMaxCapacity"])
	}
	full := raw["NominalChargeCapacity"]
	if full <= 0 {
		full = raw["AppleRawMaxCapacity"]
	}
	if d := raw["DesignCapacity"]; d > 0 && full > 0 && full*10 <= 12*d {
		b["health"] = min(int64(100), (100*full+d/2)/d)
		b["full"] = full
		b["design"] = d
	}
	if v, ok := raw["CycleCount"]; ok && v >= 0 && v < 100000 {
		b["cycles"] = v
	}
	if v, ok := raw["Temperature"]; ok && v > 0 && v < 9000 {
		b["temp"] = float64(v) / 100
	}
	if v, ok := raw["ExternalConnected"]; ok {
		state := "On battery"
		if v != 0 {
			state = "Plugged in"
			if raw["IsCharging"] != 0 {
				state = "Charging"
			} else if raw["FullyCharged"] != 0 {
				state = "Fully charged"
			}
		}
		b["state"] = state
	}
	ma, ok := raw["InstantAmperage"]
	if !ok {
		ma, ok = raw["Amperage"]
	}
	if mv := raw["Voltage"]; ok && mv > 1000 && mv < 30000 {
		ma = int64(int32(ma))
		w := float64(ma*mv) / 1e6
		if math.Abs(w) <= 300 {
			b["watts"] = w
		}
	}
	return b
}

type smcPacket [80]byte

func decodeSMC(kind uint32, data []byte) (float64, bool) {
	var v float64
	switch kind {
	case 0x666c7420:
		v = float64(math.Float32frombits(binary.LittleEndian.Uint32(data)))
	case 0x73703738:
		v = float64(int16(binary.BigEndian.Uint16(data))) / 256
	case 0x66706532:
		v = float64(binary.BigEndian.Uint16(data)) / 4
	case 0x75693820:
		v = float64(data[0])
	default:
		return 0, false
	}
	return v, !math.IsNaN(v) && !math.IsInf(v, 0)
}
func meanTemp(values []float64) (float64, bool) {
	sum, n := 0., 0
	for _, v := range values {
		if v >= 5 && v <= 125 {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}
