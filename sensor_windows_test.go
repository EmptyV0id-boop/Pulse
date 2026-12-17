package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Windows CI exercises the same embedded reader, handshake and cleanup as Pulse.
// A hosted VM need not expose any physical temperature or power sensors.
func TestBundledReader(t *testing.T) {
	if len(helperBytes) < 1000000 {
		t.Fatal("CPU reader absent")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { helperSession(ctx, false); close(done) }()
	for {
		select {
		case <-done:
			msg, _ := helperInfo.Load().(string)
			if !strings.HasPrefix(msg, "No CPU readings") && !strings.Contains(msg, "connected") && !strings.Contains(msg, "Partial") {
				t.Fatal(msg)
			}
			return
		case <-ctx.Done():
			t.Fatal("reader timed out")
		case <-time.After(200 * time.Millisecond):
			if v, ok := builtin.Load().(reading); ok && len(v.data) > 0 {
				cancel()
				<-done
				return
			}
		}
	}
}
