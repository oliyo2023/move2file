package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const recordSep = "|"

// restoreScriptPS1 is the static PowerShell disaster-recovery script,
// embedded so the Go binary can drop a copy next to LinkRecords.txt.
//
//go:embed assets/Restore-Links.ps1
var restoreScriptPS1 []byte

func recordPath(baseDir string) string { return filepath.Join(baseDir, "LinkRecords.txt") }
func restoreScriptPath(baseDir string) string {
	return filepath.Join(baseDir, "Restore-Links.ps1")
}

// AppendRecord appends a single "source|target" line to LinkRecords.txt.
// The base directory is created if it does not yet exist.
func AppendRecord(baseDir, src, dst string) error {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return err
	}
	p := recordPath(baseDir)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s%s%s\n", src, recordSep, dst)
	return err
}

// readRecords parses LinkRecords.txt into [source, target] pairs.
func readRecords(baseDir string) ([][2]string, error) {
	f, err := os.Open(recordPath(baseDir))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var recs [][2]string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, recordSep, 2)
		if len(parts) != 2 {
			continue
		}
		recs = append(recs, [2]string{strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])})
	}
	return recs, sc.Err()
}

// GenerateRestoreScript writes the bundled Restore-Links.ps1 next to the
// records, but only if it does not already exist (so user edits persist).
func GenerateRestoreScript(baseDir string) error {
	p := restoreScriptPath(baseDir)
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(p, restoreScriptPS1, 0644)
}
