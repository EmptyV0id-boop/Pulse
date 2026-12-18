package main

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

//go:embed sensor/PulseSensors.exe
var helperBytes []byte
var builtin, helperInfo atomic.Value
var restartSensor = make(chan bool, 1)

func helperSession(ctx context.Context, ask bool) {
	helperInfo.Store("Starting built-in CPU sensors…")
	dir, e := os.MkdirTemp("", "PulseSensors-")
	if e != nil {
		helperInfo.Store("Cannot create the sensor folder.")
		return
	}
	defer func() {
		for i := 0; i < 10; i++ {
			if os.RemoveAll(dir) == nil {
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
	}()
	path := filepath.Join(dir, "PulseSensors.exe")
	if os.WriteFile(path, helperBytes, 0700) != nil {
		helperInfo.Store("Cannot unpack the sensor helper.")
		return
	}
	ln, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		helperInfo.Store("Local CPU connection unavailable.")
		return
	}
	defer ln.Close()
	var b [24]byte
	if _, e = rand.Read(b[:]); e != nil {
		return
	}
	key := fmt.Sprintf("%x", b)
	option := "read"
	if ask {
		option = "ask"
		helperInfo.Store("Waiting for Windows approval…")
	}
	// Only the packaged CPU reader can request elevation via the settings button.
	cmd := hidden(ctx, path, option, strconv.Itoa(ln.Addr().(*net.TCPAddr).Port), key)
	cmd.Dir = dir
	if e = cmd.Start(); e != nil {
		helperInfo.Store("CPU reader could not start.")
		return
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if ask {
		select {
		case <-ctx.Done():
			return
		case err := <-done:
			if err != nil {
				helperInfo.Store("Windows approval was canceled or unavailable.")
				return
			}
		}
	}
	stop := context.AfterFunc(ctx, func() { ln.Close() })
	defer stop()
	ln.SetDeadline(time.Now().Add(15 * time.Second))
	conn, e := ln.AcceptTCP()
	if e != nil {
		helperInfo.Store("CPU reader did not connect. Check .NET Framework 4.8.")
		return
	}
	ln.Close()
	defer conn.Close()
	cancel := context.AfterFunc(ctx, func() { conn.Close() })
	defer cancel()
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 256), 1024)
	conn.SetDeadline(time.Now().Add(6 * time.Second))
	if !scanner.Scan() || scanner.Text() != key {
		helperInfo.Store("CPU reader handshake failed.")
		return
	}
	var samples cpuSamples
	for ctx.Err() == nil {
		conn.SetDeadline(time.Now().Add(20 * time.Second))
		if _, e = conn.Write([]byte{1}); e != nil || !scanner.Scan() {
			break
		}
		m := parseCPU(scanner.Text())
		if m == nil {
			break
		}
		if !samples.add(time.Now(), m) {
			helperInfo.Store("No CPU readings. Check PawnIO installation and permissions.")
			return
		}
		builtin.Store(samples)
		switch len(m) {
		case 2:
			helperInfo.Store("Built-in CPU sensors connected.")
		case 1:
			helperInfo.Store("Partial readings. Check PawnIO access.")
		case 0:
			helperInfo.Store("Waiting for fresh CPU readings…")
		}
	}
	if ctx.Err() == nil {
		helperInfo.Store("CPU reader stopped. Check PawnIO and retry.")
	}
}

func freshCPU() M {
	samples, _ := builtin.Load().(cpuSamples)
	return samples.fresh(time.Now())
}

func manageSensors(ctx context.Context) {
	superviseCPU(ctx, restartSensor, []time.Duration{2 * time.Second, 10 * time.Second, 30 * time.Second}, helperSession, func(delay time.Duration, ask bool) {
		msg, _ := helperInfo.Load().(string)
		switch {
		case delay > 0:
			msg += fmt.Sprintf(" Retrying in %d seconds.", int(delay.Seconds()))
		case ask:
			msg += " To try again, select Request Windows approval."
		default:
			msg += " Select Retry CPU sensors to try again."
		}
		helperInfo.Store(msg)
	})
}
