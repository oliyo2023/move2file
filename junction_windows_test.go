//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCreateJunction verifies the most platform-critical piece: that a real
// directory junction is created, resolves to its target, and that removing
// the junction does NOT delete the target's contents.
func TestCreateJunction(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "real_data")
	link := filepath.Join(base, "link_to_data")

	if err := os.MkdirAll(filepath.Join(target, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "hello.txt"), []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := CreateJunction(target, link); err != nil {
		t.Fatalf("CreateJunction: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(link, "hello.txt"))
	if err != nil {
		t.Fatalf("read through junction: %v", err)
	}
	if string(got) != "hi" {
		t.Fatalf("unexpected content %q", got)
	}

	fi, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link is not a reparse point: %v", fi.Mode())
	}

	// Removing the junction must leave the target intact.
	if err := os.Remove(link); err != nil {
		t.Fatalf("remove junction: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("target was deleted by removing the junction: %v", err)
	}
}
