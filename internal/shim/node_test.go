package shim

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPickNode(t *testing.T) {
	root := t.TempDir()
	shop, blog := filepath.Join(root, "shop"), filepath.Join(root, "blog")
	os.MkdirAll(filepath.Join(shop, "src"), 0o755)
	os.MkdirAll(blog, 0o755)
	os.WriteFile(filepath.Join(shop, ".nvmrc"), []byte("20\n"), 0o644)
	m := Map{NodeDefault: "24.24.0", Node: []NodeBuild{{Version: "26.15.1"}, {Version: "24.24.0"}, {Version: "20.20.2"}},
		Sites: []Site{{Name: "shop", Dir: shop}, {Name: "blog", Dir: blog, Node: "26"}}}
	for _, c := range []struct{ dir, force, want, site string }{
		{filepath.Join(shop, "src"), "", "20.20.2", "shop"},
		{blog, "", "26.15.1", "blog"},
		{root, "", "24.24.0", ""},
		{shop, "26", "26.15.1", ""},
	} {
		b, s, _, err := m.PickNode(c.dir, c.force)
		if err != nil || b.Version != c.want || (s == nil) != (c.site == "") || (s != nil && s.Name != c.site) {
			t.Errorf("%s (force %q): %s, %v, %v; want %s in %q", c.dir, c.force, b.Version, s, err, c.want, c.site)
		}
	}
	if _, _, _, err := m.PickNode(shop, "18"); err == nil {
		t.Error("forcing a Node.js kiln doesn't have should fail")
	}
	if _, _, _, err := (Map{}).PickNode(shop, ""); err == nil {
		t.Error("no Node.js should be an error")
	}
}

func TestSyncNode(t *testing.T) {
	dir := t.TempDir()
	php := filepath.Join(dir, "php.exe")
	has := func() int {
		n := 0
		for _, f := range NodeNames {
			if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
				if want, _ := os.ReadFile(php); string(b) != string(want) {
					t.Errorf("%s is an old copy", f)
				}
				n++
			}
		}
		return n
	}
	os.WriteFile(php, []byte("one"), 0o755)
	step := func(want bool, n int) {
		t.Helper()
		if err := SyncNode(dir, want); err != nil {
			t.Fatal(err)
		}
		if got := has(); got != n {
			t.Errorf("%d Node.js commands, want %d", got, n)
		}
	}
	step(false, 0)
	step(true, 3)
	os.WriteFile(php, []byte("two"), 0o755) // an update replaced php.exe
	os.Chtimes(php, time.Now(), time.Now().Add(time.Minute))
	step(true, 3)
	step(false, 0)
	if _, err := os.Stat(php); err != nil {
		t.Error("php.exe must stay")
	}
}

func TestCheckPathNode(t *testing.T) {
	shims, node := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(node, "node.exe"), nil, 0o644)
	if s := CheckPath(shims, "", node, shims, true); s.Blocker != node || s.BlockerTool != "Node.js" || !s.NeedsAdmin() {
		t.Errorf("another Node.js first: %+v", s)
	}
	if s := CheckPath(shims, "", node, shims, false); !s.OK() {
		t.Errorf("kiln has no Node.js, so another one is fine: %+v", s)
	}
}
