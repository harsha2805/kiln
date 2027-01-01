package packages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harsha2805/kiln/internal/discover"
)

func TestNodeInstallAndRemove(t *testing.T) {
	c, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	e, err := c.Find(discover.Node, "")
	if err != nil || e.Label != "lts" || !strings.HasPrefix(e.URL, "https://nodejs.org/dist/v"+e.Version+"/") {
		t.Errorf("%+v %v", e, err)
	}
	bin := t.TempDir()
	dir := Dir(bin, discover.Node, "24.1.0")
	npm := filepath.Join(dir, "node_modules", "npm")
	os.MkdirAll(npm, 0o755)
	if err := npmPrefix(dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(npm, "npmrc")); string(b) != "prefix=${APPDATA}\\npm\n" {
		t.Errorf("npmrc = %q", b)
	}
	// A folder in use is left whole rather than half deleted.
	f, err := os.Create(filepath.Join(dir, "node.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Remove(bin, discover.Node, "24.1.0"); err == nil {
		t.Skip("this system lets a folder in use be renamed")
	}
	if _, err := os.Stat(npm); err != nil {
		t.Error("a failed removal deleted files")
	}
	f.Close()
	if err := Remove(bin, discover.Node, "24.1.0"); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(filepath.Join(bin, "node")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
