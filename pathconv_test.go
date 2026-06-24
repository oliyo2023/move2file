package main

import "testing"

func TestConvertTargetPath(t *testing.T) {
	cases := []struct {
		src, drive, want string
	}{
		{`C:\Users\O_O\.cache`, "E", `E:\O_O\.cache`},
		{`c:\users\joe\AppData\Local\Foo`, "D", `D:\joe\AppData\Local\Foo`},
		{`C:\ProgramData\X`, "E", `E:\ProgramData\X`},
		{`D:\Games\Bar`, "E", `E:\Games\Bar`},
	}
	for _, c := range cases {
		if got := ConvertTargetPath(c.src, c.drive); got != c.want {
			t.Errorf("ConvertTargetPath(%q, %q) = %q, want %q", c.src, c.drive, got, c.want)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	cases := map[string]string{
		`"C:/Users/a/b/"`: `C:\Users\a\b`,
		`'C:\x\y\'`:       `C:\x\y`,
		`  C:\a\b  `:      `C:\a\b`,
		`C:/a/b/c`:        `C:\a\b\c`,
	}
	for in, want := range cases {
		if got := NormalizePath(in); got != want {
			t.Errorf("NormalizePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeDrive(t *testing.T) {
	cases := map[string]string{
		"E":   "E",
		"e":   "E",
		"E:":  "E",
		`E:\`: "E",
		"":    "E",
		"d":   "D",
	}
	for in, want := range cases {
		if got := normalizeDrive(in); got != want {
			t.Errorf("normalizeDrive(%q) = %q, want %q", in, got, want)
		}
	}
}
