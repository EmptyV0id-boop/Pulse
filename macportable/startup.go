package main

import "time"

// SMAppServiceStatusEnabled is 1. A pending request is not active.
func startInMenu(status int, hasMenu bool) bool {
	return status == 1 && hasMenu
}

// The visible dashboard has its own poller. AppKit keeps sampling when
// WebKit suspends a closed window or when a phone needs fresh data.
func shouldCollect(phoneOn, hasMenu, visible bool, age time.Duration) bool {
	return (phoneOn || hasMenu && !visible) && age > 900*time.Millisecond
}
