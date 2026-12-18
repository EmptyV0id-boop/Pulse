package main

import (
	"context"
	"testing"
	"time"
)

func TestCPUProtocol(t *testing.T) {
	a := parseCPU("cpu|53.1|62.25")
	if a["ct"] != 53.1 || a["cw"] != 62.25 {
		t.Fatal(a)
	}
	for _, s := range []string{"cpu|NaN|Inf", "cpu|0|0", "bad", "cpu|-10|9000"} {
		if len(parseCPU(s)) > 0 {
			t.Fatal(s)
		}
	}
	if len(parseCPU("cpu|48|")) != 1 {
		t.Fatal("partial data")
	}
}

func TestCPUGaps(t *testing.T) {
	var s cpuSamples
	now := time.Now()
	for i := 0; i < 10; i++ {
		s.add(now, parseCPU("cpu|58|80"))
	}
	for i := 0; i < 3; i++ {
		if !s.add(now, M{}) {
			t.Fatal("single dropout stopped reader")
		}
	}
	if !s.add(now.Add(4*time.Second), parseCPU("cpu||72")) || s.empty != 0 {
		t.Fatal("partial sample did not reset streak")
	}
	if v := s.fresh(now.Add(5 * time.Second)); v["ct"] != 58.0 || v["cw"] != 72.0 {
		t.Fatal(v)
	}
	if v := s.fresh(now.Add(6 * time.Second)); v["ct"] != nil || v["cw"] != 72.0 {
		t.Fatal("temperature stale", v)
	}
	if v := s.fresh(now.Add(10 * time.Second)); len(v) != 0 {
		t.Fatal(v)
	}
	for i := 1; i <= 4; i++ {
		if s.add(now, M{}) != (i < 4) {
			t.Fatal(i)
		}
	}
}
func TestCPURetry(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	manual := make(chan bool, 1)
	calls := make(chan bool, 8)
	waits := make(chan time.Duration, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		superviseCPU(ctx, manual, []time.Duration{time.Millisecond, time.Hour}, func(ctx context.Context, ask bool) {
			calls <- ask
		}, func(d time.Duration, ask bool) { waits <- d })
	}()
	check := func(admin bool, delay time.Duration) {
		t.Helper()
		select {
		case wait := <-waits:
			if wait != delay || <-calls != admin {
				t.Fatal("unexpected retry", wait)
			}
		case <-ctx.Done():
			t.Fatal("timeout")
		}
	}
	check(false, time.Millisecond)
	check(false, time.Hour)
	manual <- true
	check(true, 0)
	manual <- false
	check(false, time.Millisecond)
	stop()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("shutdown blocked")
	}
}
func TestCPURetryLimit(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	count := 0
	superviseCPU(ctx, make(chan bool), []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}, func(context.Context, bool) { count++ }, func(d time.Duration, _ bool) {
		if d == 0 {
			stop()
		}
	})
	if count != 4 {
		t.Fatal(count)
	}
}
