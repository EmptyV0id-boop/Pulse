package main

import (
	"strconv"
	"strings"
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
