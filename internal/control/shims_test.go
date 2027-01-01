package control

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harsha2805/kiln/internal/shim"
)

func TestSystemShimCopy(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	old := time.Now().Add(-time.Hour)
	for _, n := range shimNames {
		os.WriteFile(filepath.Join(src, n), []byte("shim kiln-shim-protocol:2"), 0o755)
		os.WriteFile(filepath.Join(dst, n), []byte("shim kiln-shim-protocol:1"), 0o755)
		os.Chtimes(filepath.Join(src, n), old, old)
	}
	if sameShims(src, dst) {
		t.Fatal("different shims compare equal")
	}
	for _, n := range shimNames {
		if err := shim.ReplaceFile(filepath.Join(src, n), filepath.Join(dst, n)); err != nil {
			t.Fatal(err)
		}
	}
	if !sameShims(src, dst) {
		t.Error("copied shims compare different, so the app would keep asking to fix them")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "php.exe")); string(b) != "shim kiln-shim-protocol:2" {
		t.Errorf("php.exe = %q", b)
	}
	if _, err := os.Stat(filepath.Join(dst, "php.exe.old")); err == nil {
		t.Error("php.exe.old left behind")
	}
}

// Every release rebuilds the shims; that alone mustn't ask for administrator
// approval again (it did until 2.2.1).
func TestRebuiltShimsStillMatch(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, n := range shimNames {
		os.WriteFile(filepath.Join(src, n), []byte("kiln 2.2.1 build, kiln-shim-protocol:1, longer"), 0o755)
		os.WriteFile(filepath.Join(dst, n), []byte("kiln 2.1.2 build, KILN_ROOT"), 0o755) // before the marker
	}
	if !sameShims(src, dst) {
		t.Error("a rebuilt shim that works the same compares different")
	}
	os.WriteFile(filepath.Join(dst, "composer.exe"), []byte("devstack DEVSTACK_ROOT"), 0o755)
	if sameShims(src, dst) {
		t.Error("a devstack 1.x shim compares the same")
	}
	os.Remove(filepath.Join(dst, "composer.exe"))
	if sameShims(src, dst) {
		t.Error("a missing copy compares the same")
	}
}
