package main

import "os"

// elevatedMarkerArg is a hidden argument injected when RelaunchAsAdmin spawns
// the elevated child. If the child starts up, finds this marker, and yet
// IsElevated() is still false, elevation genuinely failed and the child must
// NOT try to relaunch again — otherwise an elevation glitch turns into an
// infinite cascade of windows (the bug we are guarding against).
const elevatedMarkerArg = "--__m2f_elevated"

// hasElevatedMarker reports whether this process was spawned by our own
// elevation attempt.
func hasElevatedMarker() bool {
	for _, a := range os.Args[1:] {
		if a == elevatedMarkerArg {
			return true
		}
	}
	return false
}

// stripElevatedMarker removes the internal elevation marker from os.Args so
// the flag package does not choke on it (it starts with "-"). Safe to call
// unconditionally.
func stripElevatedMarker() {
	if !hasElevatedMarker() {
		return
	}
	filtered := []string{os.Args[0]}
	for _, a := range os.Args[1:] {
		if a != elevatedMarkerArg {
			filtered = append(filtered, a)
		}
	}
	os.Args = filtered
}
