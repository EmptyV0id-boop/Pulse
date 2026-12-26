package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPhoneSpecFields(t *testing.T) {
	m := mobileData(M{"model": "Test CPU", "gpu": "Test GPU", "serial": "PRIVATE", "pci": "PRIVATE", "hostname": "PRIVATE"}, "")
	var specs hardwareSpecs
	if err := json.Unmarshal([]byte(`{"Modules":[{"Maker":"Test","Bytes":17179869184,"SerialNumber":"PRIVATE"}],"Drives":[{"Model":"NVMe","Bytes":2000000000000,"Path":"PRIVATE"}]}`), &specs); err != nil {
		t.Fatal(err)
	}
	m["specs"] = &specs
	b, err := json.Marshal(m)
	if err != nil || strings.Contains(string(b), "PRIVATE") || m["model"] != "Test CPU" || m["gpu"] != "Test GPU" || specs.Drives[0].Bytes != 2000000000000 || specs.Modules[0].Bytes != 16<<30 {
		t.Fatal(string(b), err)
	}
}
func TestInventoryNonblocking(t *testing.T) {
	var c specCache
	done := make(chan struct{})
	query := func() *hardwareSpecs { <-done; return &hardwareSpecs{CPU: "Example"} }
	if c.read(query) != nil {
		t.Fatal("unexpected cached value")
	}
	close(done)
	for i := 0; i < 100; i++ {
		if s := c.read(query); s != nil && s.CPU == "Example" {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatal("inventory did not refresh")
}
