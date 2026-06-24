package main

import "fmt"

// printf is a thin wrapper kept so spinner/progress code reads cleanly.
func printf(format string, a ...any) { fmt.Printf(format, a...) }

// fmtClearLine erases the current terminal line (CR + "erase to end of line").
// Requires ANSI support, which enableANSI() turns on under Windows 10+.
func fmtClearLine() { fmt.Print("\r\033[K") }
