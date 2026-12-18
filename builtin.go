package main

import (
	"context"
	"strconv"
	"strings"
	"time"
)

func parseCPU(line string) M {
	fields := strings.Split(line, "|")
	if len(fields) != 3 || fields[0] != "cpu" {
		return nil
	}
	m := M{}
	if v, e := strconv.ParseFloat(fields[1], 64); e == nil && v > 0 && v < 150 {
		m["ct"] = v
	}
	if v, e := strconv.ParseFloat(fields[2], 64); e == nil && v > 0 && v < 2000 {
		m["cw"] = v
	}
	return m
}

// Publish by value. A good power sample must never extend a temperature's lifetime.
type cpuValue struct {
	at    time.Time
	value float64
}
type cpuSamples struct {
	service     bool
	temp, power cpuValue
	empty       int
}

func (s *cpuSamples) add(now time.Time, m M) bool {
	if len(m) == 0 {
		s.empty++
		return s.empty < 4
	}
	s.empty = 0
	if n, ok := m["ct"].(float64); ok {
		s.temp = cpuValue{now, n}
	}
	if n, ok := m["cw"].(float64); ok {
		s.power = cpuValue{now, n}
	}
	return true
}
func (s cpuSamples) fresh(now time.Time) M {
	m := M{}
	if !s.temp.at.IsZero() && now.Sub(s.temp.at) < 6*time.Second {
		m["ct"] = s.temp.value
	}
	if !s.power.at.IsZero() && now.Sub(s.power.at) < 6*time.Second {
		m["cw"] = s.power.value
	}
	return m
}

// The manual button can interrupt either an active session or a retry delay.
// Never repeat a Windows approval request without a new click.
func superviseCPU(ctx context.Context, manual <-chan bool, delays []time.Duration, run func(context.Context, bool), status func(time.Duration, bool)) {
	ask, attempt := false, 0
	for ctx.Err() == nil {
		child, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		start := time.Now()
		go func(elevate bool) { defer close(done); run(child, elevate) }(ask)
		select {
		case <-ctx.Done():
			cancel()
			<-done
			return
		case ask = <-manual:
			cancel()
			<-done
			attempt = 0
			continue
		case <-done:
			cancel()
		}
		if ctx.Err() != nil {
			return
		}
		if time.Since(start) >= time.Minute {
			attempt = 0
		}
		var retry <-chan time.Time
		var delay time.Duration
		if !ask && attempt < len(delays) {
			delay = delays[attempt]
			attempt++
			retry = time.After(delay)
		}
		status(delay, ask)
		select {
		case <-ctx.Done():
			return
		case ask = <-manual:
			attempt = 0
		case <-retry:
		}
	}
}
