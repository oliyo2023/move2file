package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPickByNumbers(t *testing.T) {
	// 3 movable + 1 link + 1 missing
	items := []discovered{
		{candidateEntry: candidateEntry{label: "a"}, path: "a", exists: true, isLink: false, size: 100},
		{candidateEntry: candidateEntry{label: "b"}, path: "b", exists: true, isLink: false, size: 50},
		{candidateEntry: candidateEntry{label: "c"}, path: "c", exists: true, isLink: true}, // ranked after
		{candidateEntry: candidateEntry{label: "d"}, path: "d", exists: true, isLink: false, size: 10},
		{candidateEntry: candidateEntry{label: "e"}, path: "e", exists: false},
	}
	// discoverCandidates sorts, but pickByNumbers works on the given order;
	// buildMenu assigns numbers only to exists && !isLink entries in order.
	picked := pickByNumbers(items, []int{1, 3})
	if len(picked) != 2 {
		t.Fatalf("want 2 picked, got %d (%+v)", len(picked), picked)
	}
	// numbers are assigned in order to movable items: a=1, b=2, d=3 (c skipped)
	if picked[0].path != "a" || picked[1].path != "d" {
		t.Fatalf("wrong pick: %+v", picked)
	}
}

// TestDiscoverAndMenuFlow builds a fake user profile with a couple of known
// candidate dirs and confirms discovery finds them with sensible sizes, and
// that pickByNumbers returns the right absolute paths.
func TestDiscoverAndMenuFlow(t *testing.T) {
	home := t.TempDir()
	// Create ".cache" with a file, and ".conda" with a file.
	mustWrite := func(rel, file string, n int64) {
		dir := filepath.Join(home, rel)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		data := make([]byte, n)
		if err := os.WriteFile(filepath.Join(dir, file), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(".cache", "x.bin", 1024)
	mustWrite(".conda", "y.bin", 2048)

	items := discoverCandidates(context.Background(), home)
	byPath := map[string]discovered{}
	for _, d := range items {
		byPath[filepath.Clean(d.path)] = d
	}
	c, ok := byPath[filepath.Join(home, ".cache")]
	if !ok {
		t.Fatal(".cache not discovered")
	}
	if !c.exists || c.isLink || c.size != 1024 {
		t.Errorf("unexpected .cache discovery: %+v", c)
	}

	// Selecting #1 returns the largest discovered dir (.conda, 2048B).
	picked := pickByNumbers(items, []int{1})
	if len(picked) != 1 {
		t.Fatalf("want 1 pick, got %d", len(picked))
	}
	if filepath.Clean(picked[0].path) != filepath.Join(home, ".conda") {
		t.Errorf("picked wrong path: %s", picked[0].path)
	}
}
