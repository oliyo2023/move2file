//go:build windows

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestBatchMoveWithJunctions simulates the full multi-directory pipeline on a
// fake "E drive" (a temp dir): discovers nothing here but exercises
// validate -> performMove for two dirs, then commits, confirming real
// junctions resolve to the relocated data.
func TestBatchMoveWithJunctions(t *testing.T) {
	// We cannot rely on drive letters in a test, so we relocate within a
	// temp "system" tree to a temp "target" tree and create junctions there.
	root := t.TempDir()
	sys := filepath.Join(root, "C", "Users", "bob") // fake C:\Users\bob
	dst := filepath.Join(root, "E", "bob")          // fake E:\bob (Users stripped)

	for _, d := range []string{".cache", ".conda"} {
		dir := filepath.Join(sys, d)
		os.MkdirAll(dir, 0755)
		os.WriteFile(filepath.Join(dir, "data.txt"), []byte("hello-"+d), 0644)
	}

	srcs := []string{
		filepath.Join(sys, ".cache"),
		filepath.Join(sys, ".conda"),
	}
	// ConvertTargetPath maps C:\Users\bob\.cache -> <drive>:\.cache, but here
	// we control destinations manually by using performMove directly.
	dsts := []string{
		filepath.Join(dst, ".cache"),
		filepath.Join(dst, ".conda"),
	}

	var done []*moveResult
	for i := range srcs {
		r, err := performMove(context.Background(), srcs[i], dsts[i], 4, nil)
		if err != nil {
			t.Fatalf("performMove %d: %v", i, err)
		}
		done = append(done, r)
	}

	// Junctions must resolve to the relocated data.
	for i := range srcs {
		got, err := os.ReadFile(filepath.Join(srcs[i], "data.txt"))
		if err != nil {
			t.Fatalf("read through junction %d: %v", i, err)
		}
		want := "hello-" + filepath.Base(srcs[i])
		if string(got) != want {
			t.Errorf("junction %d content = %q, want %q", i, got, want)
		}
		// Backups exist alongside.
		if _, err := os.Stat(done[i].backup); err != nil {
			t.Errorf("backup %d missing: %v", i, err)
		}
	}

	// Commit: delete backups, then junctions must still work.
	deleteBackups(done)
	for i := range srcs {
		got, err := os.ReadFile(filepath.Join(srcs[i], "data.txt"))
		if err != nil || string(got) != "hello-"+filepath.Base(srcs[i]) {
			t.Errorf("after commit, junction %d broken", i)
		}
	}
}
