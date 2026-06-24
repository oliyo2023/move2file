//go:build !windows

package main

import "errors"

// IsElevated is unsupported off Windows; report true so the tool does not
// loop trying to relaunch itself on platforms that have no UAC concept.
func IsElevated() bool { return true }

// RelaunchAsAdmin always errors on non-Windows platforms.
func RelaunchAsAdmin() error { return errors.New("管理员提权仅在 Windows 上支持") }
