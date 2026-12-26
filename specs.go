package main

import (
	"sync"
	"sync/atomic"
	"time"
)

// Only model and capacity fields are exposed to paired dashboards.
type moduleSpec struct {
	Maker, Part string
	Bytes       uint64
	Type, Rate  int
}
type driveSpec struct {
	Model      string
	Bytes      uint64
	Media, Bus int
}
type hardwareSpecs struct {
	CPU            string
	Cores, Threads int
	GPUs           []string
	Modules        []moduleSpec
	Drives         []driveSpec
}

// Keep inventory queries off the monitoring path. Recheck periodically for
// attached drives, retaining the last good result through a failed refresh.
type specCache struct {
	mu    sync.Mutex
	next  time.Time
	value atomic.Pointer[hardwareSpecs]
}

func (c *specCache) read(query func() *hardwareSpecs) *hardwareSpecs {
	c.mu.Lock()
	if time.Now().After(c.next) {
		c.next = time.Now().Add(15 * time.Minute)
		go func() {
			if data := query(); data != nil {
				c.value.Store(data)
			} else {
				c.mu.Lock()
				c.next = time.Now().Add(time.Minute)
				c.mu.Unlock()
			}
		}()
	}
	c.mu.Unlock()
	return c.value.Load()
}
