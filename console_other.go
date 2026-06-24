//go:build !windows

package main

// enableANSI is a no-op on non-Windows platforms (terminals already
// support ANSI escapes). This tool only fully functions on Windows.
func enableANSI() {}
