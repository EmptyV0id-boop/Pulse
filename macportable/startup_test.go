package main

import (
	"testing"
	"time"
)

func TestStartup(t *testing.T) {
	for _, status := range []int{0, 1, 2, 3} {
		if startInMenu(status, false) || startInMenu(status, true) != (status == 1) {
			t.Fatalf("unsafe launch for status %d", status)
		}
	}
}
func TestBackgroundSampling(t *testing.T) {
	for _, c := range []struct{ phone, menu, visible, want bool }{
		{false, true, false, true}, {false, true, true, false}, {true, false, true, true}, {true, true, false, true}, {false, false, false, false},
	} {
		if shouldCollect(c.phone, c.menu, c.visible, time.Second) != c.want || shouldCollect(c.phone, c.menu, c.visible, time.Millisecond*200) {
			t.Fatal(c)
		}
	}
}
