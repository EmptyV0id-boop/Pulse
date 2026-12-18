package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in for the disposable, elevated Windows release runner only.
func TestServiceCycle(t *testing.T) {
	if os.Getenv("PULSE_TEST_SERVICE") != "1" || os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("requires disposable Windows CI")
	}
	if serviceState(cpuService) != "Not installed" {
		t.Fatal("service name already in use")
	}
	path := filepath.Join(t.TempDir(), "PulseSensorSetup.exe")
	if err := os.WriteFile(path, setupImage, 0700); err != nil {
		t.Fatal(err)
	}
	setup := func(op string) error {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, path, op).CombinedOutput()
		t.Log(op, string(out))
		return err
	}
	if err := setup("install"); err != nil {
		t.Fatal("installation", err)
	}
	defer func() {
		if err := setup("remove"); err != nil {
			t.Error("removal", err)
		}
		if s := serviceState(cpuService); s != "Not installed" {
			t.Error("after removal", s)
		}
		if _, m := serviceSample(); m != nil {
			t.Error("channel still active")
		}
	}()
	if serviceState(cpuService) != "Running" {
		t.Fatal("service did not start")
	}
	if err := setup("install"); err == nil {
		t.Fatal("unexpected overwrite")
	}
	for attempt := 0; attempt < 2; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		done := make(chan struct{})
		helperInfo.Store("")
		go func() { defer close(done); cpuSession(ctx, false) }()
		for ctx.Err() == nil {
			if msg, _ := helperInfo.Load().(string); strings.HasPrefix(msg, "CPU service connected") {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		err := ctx.Err()
		cancel()
		<-done
		if err != nil {
			t.Fatalf("no service sample: %v", helperInfo.Load())
		}
	}
}
