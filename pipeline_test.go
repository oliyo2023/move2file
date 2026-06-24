package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCopyTreeAndRecords round-trips the copy + record + restore-script
// pipeline end to end on temp dirs (no elevation, no real junction needed).
func TestCopyTreeAndRecords(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	dst := filepath.Join(base, "dst")
	out := filepath.Join(base, "out")

	// Build a small source tree.
	os.MkdirAll(filepath.Join(src, "a", "b"), 0755)
	os.WriteFile(filepath.Join(src, "root.txt"), []byte("root"), 0644)
	os.WriteFile(filepath.Join(src, "a", "f.txt"), []byte("a-f"), 0644)
	os.WriteFile(filepath.Join(src, "a", "b", "deep.txt"), []byte("deep"), 0644)

	stats, err := CopyTree(context.Background(), src, dst, 4, nil)
	if err != nil {
		t.Fatalf("CopyTree: %v", err)
	}
	if stats.Files != 3 || stats.Directories != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	got, _ := os.ReadFile(filepath.Join(dst, "a", "b", "deep.txt"))
	if string(got) != "deep" {
		t.Fatalf("deep file content mismatch: %q", got)
	}

	// Records + restore script generation.
	if err := AppendRecord(out, src, dst); err != nil {
		t.Fatal(err)
	}
	recs, err := readRecords(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0][0] != src || recs[0][1] != dst {
		t.Fatalf("unexpected records: %+v", recs)
	}
	if err := GenerateRestoreScript(out); err != nil {
		t.Fatal(err)
	}
	ps1, err := os.ReadFile(restoreScriptPath(out))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ps1), "LinkRecords.txt") || !strings.Contains(string(ps1), "Junction") {
		t.Fatalf("restore script looks wrong")
	}
	// Generating again must be a no-op (file already exists).
	info1, _ := os.Stat(restoreScriptPath(out))
	_ = GenerateRestoreScript(out)
	info2, _ := os.Stat(restoreScriptPath(out))
	if info1.ModTime() != info2.ModTime() {
		t.Fatal("GenerateRestoreScript overwrote an existing file")
	}
}
