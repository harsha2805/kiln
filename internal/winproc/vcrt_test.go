package winproc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRuntimeFloor(t *testing.T) {
	for _, c := range []struct {
		major, minor int
		want         string
	}{{14, 51, "14.50"}, {14, 44, "14.40"}, {14, 29, "14.20"}, {14, 50, "14.50"}} {
		if got := RuntimeFloor(c.major, c.minor); got != c.want {
			t.Errorf("RuntimeFloor(%d, %d) = %s, want %s", c.major, c.minor, got, c.want)
		}
	}
}

func TestRuntimeTooOld(t *testing.T) {
	for _, c := range []struct {
		have, floor string
		want        bool
	}{
		{"14.38.33135", "14.50", true}, // VS 2022 runtime, PHP 8.6
		{"14.44.35211", "14.50", true},
		{"14.50.35710", "14.50", false},
		{"14.52.37029", "14.50", false},
		{"14.38.33135", "14.40", true}, // PHP 8.4/8.5 builds
		{"14.42.34433", "14.40", false},
		{"14.29.30139", "14.20", false}, // PHP 8.1-8.3
		{"", "14.50", false},            // unknown: reported elsewhere
		{"junk", "14.50", false},
	} {
		if got := RuntimeTooOld(c.have, c.floor); got != c.want {
			t.Errorf("RuntimeTooOld(%q, %q) = %v, want %v", c.have, c.floor, got, c.want)
		}
	}
}

func TestLinkerVersionOfOwnBinary(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if filepath.Ext(exe) != ".exe" {
		t.Skip("not a PE file on this OS")
	}
	// Go's linker writes its own version (3.x), which is enough to see the
	// header is read.
	if major, _, err := LinkerVersion(exe); err != nil || major == 0 {
		t.Fatalf("LinkerVersion(%s) = %d, %v", exe, major, err)
	}
	if _, _, err := LinkerVersion(filepath.Join(t.TempDir(), "missing.exe")); err == nil {
		t.Fatal("no error for a missing file")
	}
}
