package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"time"
)

// The Streamlabs Desktop local TCP interface accepts newline-delimited JSON-RPC.
// Only these fixed read requests are sent. No browser-supplied RPC or address.
type slSample struct {
	State     string
	Recording string
	FPS       *float64
	Kbps      *float64
	Dropped   *float64
	Skipped   *float64
}
type slStatus struct {
	StreamingStatus string
	RecordingStatus string
}
type slPerformance struct {
	Bandwidth, StreamingBandwidth, FrameRate, NumberDroppedFrames, NumberSkippedFrames *float64
}
type slClient struct {
	conn      net.Conn
	scanner   *bufio.Scanner
	id        int
	modelOnly bool
}

func newSL(c net.Conn) *slClient {
	s := bufio.NewScanner(c)
	s.Buffer(make([]byte, 4096), 256<<10)
	return &slClient{conn: c, scanner: s}
}
func (c *slClient) read(resource, method string, dst any) error {
	c.id++
	if err := c.conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	if err := json.NewEncoder(c.conn).Encode(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": map[string]any{"resource": resource, "args": []string{}}}); err != nil {
		return err
	}
	for i := 0; i < 10 && c.scanner.Scan(); i++ {
		var r struct {
			ID     int
			Result json.RawMessage
			Error  json.RawMessage
		}
		if json.Unmarshal(c.scanner.Bytes(), &r) != nil || r.ID != c.id {
			continue
		}
		if len(r.Result) == 0 || string(r.Result) == "null" {
			return errors.New("Streamlabs data unavailable")
		}
		return json.Unmarshal(r.Result, dst)
	}
	return errors.New("Streamlabs stopped responding")
}
func (c *slClient) sample() (slSample, error) {
	var s slStatus
	if e := c.read("StreamingService", "getModel", &s); e != nil || s.StreamingStatus == "" {
		return slSample{}, errors.New("Streamlabs status unavailable")
	}
	out := slSample{State: s.StreamingStatus, Recording: s.RecordingStatus}
	var p slPerformance
	if !c.modelOnly {
		if c.read("PerformanceService", "state", &p) != nil || p.FrameRate == nil || p.StreamingBandwidth == nil {
			c.modelOnly = true
		}
	}
	if c.modelOnly {
		p = slPerformance{}
		if e := c.read("PerformanceService", "getModel", &p); e != nil {
			return out, e
		}
	}
	out.FPS = p.FrameRate
	if s.StreamingStatus == "live" {
		out.Kbps = p.StreamingBandwidth
		if out.Kbps == nil {
			out.Kbps = p.Bandwidth
		}
		out.Dropped = p.NumberDroppedFrames
	}
	if s.StreamingStatus == "live" || s.RecordingStatus == "recording" {
		out.Skipped = p.NumberSkippedFrames
	}
	return out, nil
}

var slLatest atomic.Value

func watchStreamlabs(ctx context.Context) {
	dialer := net.Dialer{Timeout: time.Second}
	for ctx.Err() == nil {
		conn, err := dialer.DialContext(ctx, "tcp4", "127.0.0.1:28194")
		if err == nil {
			client := newSL(conn)
			for ctx.Err() == nil {
				sample, e := client.sample()
				if e != nil {
					if sample.State == "" {
						sample.State = "unavailable"
					}
					slLatest.Store(sample)
					break
				}
				slLatest.Store(sample)
				select {
				case <-ctx.Done():
					conn.Close()
					return
				case <-time.After(1500 * time.Millisecond):
				}
			}
			conn.Close()
		} else {
			slLatest.Store(slSample{})
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
