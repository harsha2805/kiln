package sites

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// nginx stops for every site when one path has a $ in it.
func TestDollarFoldersAreSkipped(t *testing.T) {
	www, other := t.TempDir(), filepath.Join(t.TempDir(), "a$b")
	os.MkdirAll(filepath.Join(www, "$shop"), 0o755)
	os.MkdirAll(filepath.Join(www, "blog"), 0o755)
	os.MkdirAll(other, 0o755)
	list, warns, err := Scan(www, []Project{{Name: "app", Dir: other}})
	if err != nil || len(list) != 1 || list[0].Slug != "blog" {
		t.Fatalf("sites %+v, %v; want only blog", list, err)
	}
	if len(warns) != 2 || !strings.Contains(warns[0], "app: not served") || !strings.Contains(warns[1], "$shop: not served") {
		t.Errorf("warnings %q", warns)
	}
}
