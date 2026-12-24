package main

import (
	"encoding/json"
	"net"
	"reflect"
	"testing"
)

func TestStreamlabs(t *testing.T) {
	for _, fallback := range []bool{true, false} {
		cli, srv := net.Pipe()
		c := newSL(cli)
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer srv.Close()
			d := json.NewDecoder(srv)
			enc := json.NewEncoder(srv)
			for {
				var q struct {
					ID     int
					Method string
					Params struct {
						Resource string
						Args     []any
					}
				}
				if d.Decode(&q) != nil {
					return
				}
				if len(q.Params.Args) != 0 {
					t.Error("unexpected args")
					return
				}
				resp := map[string]any{"id": q.ID, "jsonrpc": "2.0"}
				switch q.Params.Resource + "." + q.Method {
				case "StreamingService.getModel":
					resp["result"] = map[string]any{"streamingStatus": "live", "recordingStatus": "recording"}
				case "PerformanceService.state":
					if fallback {
						resp["error"] = map[string]any{"code": -32601}
					} else {
						resp["result"] = map[string]any{"frameRate": 60, "streamingBandwidth": 25000, "numberDroppedFrames": 2, "numberSkippedFrames": 4}
					}
				case "PerformanceService.getModel":
					resp["result"] = map[string]any{"frameRate": 60, "bandwidth": 25000, "numberDroppedFrames": 2}
				default:
					t.Error("unexpected RPC")
					return
				}
				if enc.Encode(resp) != nil {
					return
				}
			}
		}()
		for i := 0; i < 2; i++ {
			got, e := c.sample()
			if e != nil || got.State != "live" || got.Recording != "recording" || got.Kbps == nil || *got.Kbps != 25000 || got.FPS == nil || *got.FPS != 60 || got.Dropped == nil || *got.Dropped != 2 || (!fallback && (got.Skipped == nil || *got.Skipped != 4)) || (fallback && got.Skipped != nil) {
				t.Fatal(got, e)
			}
		}
		cli.Close()
		<-done
		if got, e := c.sample(); e == nil || !reflect.DeepEqual(got, slSample{}) {
			t.Error("disconnected client retained sample")
		}
	}
}
