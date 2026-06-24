package main

// ANSI color escape codes. On Windows 10+ these are emitted after
// enableANSI() enables virtual terminal processing on the console.
const (
	cReset   = "\x1b[0m"
	cCyan    = "\x1b[36m"
	cGreen   = "\x1b[32m"
	cYellow  = "\x1b[33m"
	cRed     = "\x1b[31m"
	cMagenta = "\x1b[35m"
)

func wrap(code, s string) string { return code + s + cReset }

func cyan(s string) string    { return wrap(cCyan, s) }
func green(s string) string   { return wrap(cGreen, s) }
func yellow(s string) string  { return wrap(cYellow, s) }
func red(s string) string     { return wrap(cRed, s) }
func magenta(s string) string { return wrap(cMagenta, s) }
