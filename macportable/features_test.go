package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestBattery(t *testing.T) {
	r := map[string]int64{"CurrentCapacity": 74, "MaxCapacity": 100, "NominalChargeCapacity": 5800, "DesignCapacity": 6000, "ExternalConnected": 1, "IsCharging": 1, "Voltage": 12000, "InstantAmperage": 1500, "Temperature": 3150, "CycleCount": 0}
	b := battery(r)
	if b["level"] != int64(74) || b["health"] != int64(97) || b["temp"] != 31.5 || b["watts"] != 18.0 || b["state"] != "Charging" || b["cycles"] != int64(0) {
		t.Fatal(b)
	}
	r["InstantAmperage"] = 4294966296
	if battery(r)["watts"] != -12.0 {
		t.Fatal("signed current")
	}
	if len(battery(nil)) != 0 {
		t.Fatal("unavailable data")
	}
}
func TestSensors(t *testing.T) {
	data := make([]byte, 4)
	for _, v := range []float32{0, 43.5, 2510} {
		binary.LittleEndian.PutUint32(data, math.Float32bits(v))
		got, ok := decodeSMC(0x666c7420, data)
		if !ok || got != float64(v) {
			t.Fatal(v)
		}
	}
	if v, ok := decodeSMC(0x66706532, []byte{0x1f, 0x40}); !ok || v != 2000 {
		t.Fatal(v)
	}
	if v, ok := meanTemp([]float64{0, 40, 50, 255, math.NaN()}); !ok || v != 45 {
		t.Fatal(v)
	}
	if _, ok := meanTemp(nil); ok {
		t.Fatal("missing temperatures")
	}
}
func TestVersions(t *testing.T) {
	if !newer("mac-v1.10.0-beta.1", current) || newer("v9.9.9", current) || newer(current, current) {
		t.Fatal("version order")
	}
	if _, e := chooseUpdate([]releaseInfo{{Tag: "mac-v2.0.0-beta.1"}}, current); e == nil {
		t.Fatal("missing asset")
	}
}
func TestRejectBadArchive(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.Create("Pulse.app/Contents/../../outside")
	f.Write([]byte("bad"))
	w.Close()
	a := asset{Size: int64(b.Len()), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(b.Bytes()))}
	if unpack(b.Bytes(), a, t.TempDir()) == nil {
		t.Fatal("unsafe path")
	}
}
func TestPublishedUpdate(t *testing.T) {
	want := os.Getenv("PULSE_EXPECT_TAG")
	if want == "" {
		t.Skip()
	}
	o, e := lookup("mac-v0.0.0-beta.1")
	if e != nil || o.Tag != want {
		t.Fatal(o.Tag, e)
	}
	data, e := get(o.File.URL, o.File.Size)
	if e != nil {
		t.Fatal(e)
	}
	if e = unpack(data, o.File, t.TempDir()); e != nil {
		t.Fatal(e)
	}
	if dst := os.Getenv("PULSE_TEST_ZIP"); dst != "" {
		if e = os.WriteFile(dst, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	data[0] ^= 1
	if unpack(data, o.File, t.TempDir()) == nil {
		t.Fatal("altered file")
	}
}
