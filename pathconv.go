package main

import (
	"regexp"
	"strings"
)

// usersDriveRe matches a path that starts with "<drive>:\Users\", e.g.
// "C:\Users\O_O\.cache".
var usersDriveRe = regexp.MustCompile(`(?i)^[a-zA-Z]:\\Users\\`)

// drivePrefixRe matches just the leading "<drive>:" of an absolute path.
var drivePrefixRe = regexp.MustCompile(`(?i)^[a-zA-Z]:`)

// NormalizePath cleans up interactive user input: trims surrounding
// whitespace, quotes and trailing slashes, and normalizes forward slashes
// to backslashes.
func NormalizePath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, `"'`)
	p = strings.TrimRight(p, `\/`)
	p = strings.ReplaceAll(p, `/`, `\`)
	return p
}

// ConvertTargetPath maps a source path onto the target drive, mirroring the
// original PowerShell logic:
//
//	C:\Users\O_O\.cache  -> E:\O_O\.cache   (the \Users\ layer is stripped)
//	C:\ProgramData\X     -> E:\ProgramData\X (only the drive letter changes)
func ConvertTargetPath(sourcePath, targetDrive string) string {
	if usersDriveRe.MatchString(sourcePath) {
		return usersDriveRe.ReplaceAllString(sourcePath, targetDrive+`:\`)
	}
	return drivePrefixRe.ReplaceAllString(sourcePath, targetDrive+`:`)
}

// normalizeDrive returns a single uppercase drive letter, defaulting to "E".
func normalizeDrive(d string) string {
	d = strings.TrimSpace(d)
	d = strings.TrimSuffix(strings.TrimSuffix(d, ":"), `\`)
	if d == "" {
		return "E"
	}
	return strings.ToUpper(d[:1])
}
