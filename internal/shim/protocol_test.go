package shim

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestMarkerMatchesProtocol(t *testing.T) {
	if Marker != markerPrefix+strconv.Itoa(Protocol) {
		t.Fatalf("Marker %q doesn't carry Protocol %d", Marker, Protocol)
	}
}

func TestFileProtocol(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]struct {
		body string
		want int
	}{
		"marked.exe":   {"MZ...junk " + markerPrefix + "7\x00more", 7},
		"kiln22.exe":   {"MZ...os.Getenv KILN_ROOT KILN_PHP", 1},
		"devstack.exe": {"MZ...DEVSTACK_ROOT", 0},
	}
	for name, c := range cases {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(c.body), 0o644)
		if got := FileProtocol(p); got != c.want {
			t.Errorf("%s: FileProtocol = %d, want %d", name, got, c.want)
		}
	}
	if got := FileProtocol(filepath.Join(dir, "missing.exe")); got != -1 {
		t.Errorf("missing file: %d, want -1", got)
	}
	// A rewritten file is read again, not answered from the cache.
	p := filepath.Join(dir, "kiln22.exe")
	os.WriteFile(p, []byte("MZ "+markerPrefix+"2 and longer than before"), 0o644)
	if got := FileProtocol(p); got != 2 {
		t.Errorf("after rewrite: %d, want 2", got)
	}
}
