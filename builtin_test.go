package main

import "testing"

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
