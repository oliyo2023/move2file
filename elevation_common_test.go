package main

import (
	"os"
	"testing"
)

func TestStripElevatedMarker(t *testing.T) {
	saved := append([]string(nil), os.Args...)
	defer func() { os.Args = saved }()

	// Marker present among real args -> must be removed, others preserved.
	os.Args = []string{"prog.exe", "-src", "C:\\path with space", elevatedMarkerArg, "-y"}
	stripElevatedMarker()
	if hasElevatedMarker() {
		t.Fatalf("marker not stripped: %v", os.Args)
	}
	want := []string{"prog.exe", "-src", "C:\\path with space", "-y"}
	if len(os.Args) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(os.Args), len(want), os.Args)
	}
	for i := range want {
		if os.Args[i] != want[i] {
			t.Errorf("arg[%d] = %q, want %q", i, os.Args[i], want[i])
		}
	}

	// No marker -> args untouched.
	os.Args = []string{"prog.exe", "-restore"}
	stripElevatedMarker()
	if hasElevatedMarker() {
		t.Fatal("false positive marker detection")
	}
	if len(os.Args) != 2 {
		t.Fatalf("args changed unexpectedly: %v", os.Args)
	}
}
