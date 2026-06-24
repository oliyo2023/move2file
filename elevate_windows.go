//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// IsElevated reports whether the current process token is elevated, i.e. the
// process is running with administrator rights under UAC.
//
// This uses TokenElevation via token.IsElevated(), the officially recommended
// and most reliable check. It is the direct equivalent of the PowerShell
//
//	[Security.Principal.WindowsPrincipal]::new(...).IsInRole(
//	    [Security.Principal.WindowsBuiltInRole]::Administrator)
//
// check used by the original script.
//
// NOTE: a previous version used token.IsMember(Administrators SID), which is
// unreliable in some configurations and caused elevation to loop forever.
func IsElevated() bool {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// RelaunchAsAdmin starts a new copy of this executable with administrator
// privileges via the UAC "runas" verb. It injects elevatedMarkerArg into the
// child's arguments so the child can detect an elevation *failure* and stop
// instead of looping. Each argument is properly escaped (handles paths with
// spaces / quotes) via windows.EscapeArg.
//
// The caller should exit after this so the elevated process takes over.
func RelaunchAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}

	// Rebuild the command line with correct per-argument escaping, then
	// append our internal marker so the child knows it already attempted
	// elevation.
	var b strings.Builder
	for _, a := range os.Args[1:] {
		b.WriteString(windows.EscapeArg(a))
		b.WriteByte(' ')
	}
	b.WriteString(windows.EscapeArg(elevatedMarkerArg))
	args := b.String()

	verb, _ := windows.UTF16PtrFromString("runas")
	exeP, _ := windows.UTF16PtrFromString(exe)
	cwdP, _ := windows.UTF16PtrFromString(cwd)
	argP, _ := windows.UTF16PtrFromString(args)

	const swShownormal = 1
	if err := windows.ShellExecute(0, verb, exeP, argP, cwdP, swShownormal); err != nil {
		return fmt.Errorf("请求管理员权限失败 (用户可能拒绝了 UAC 提示，或 UAC 被策略禁用): %w", err)
	}
	return nil
}
