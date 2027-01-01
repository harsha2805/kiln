package nodever

import (
	"os"
	"path/filepath"
	"testing"
)

var installed = []string{"26.15.1", "24.24.0", "22.24.0", "22.4.1", "20.20.2", "18.20.8"}

func TestChoose(t *testing.T) {
	cases := []struct {
		want, version string
		missing       bool
	}{
		{"", "24.24.0", false},
		{"22", "22.24.0", false},
		{"v22.4", "22.4.1", false},
		{"22.4.1", "22.4.1", false},
		{"22.4.2", "24.24.0", true},
		{"16", "24.24.0", true},
		{"lts/*", "24.24.0", false},
		{"lts/iron", "20.20.2", false},
		{"lts/Hydrogen", "18.20.8", false},
		{"lts/nope", "24.24.0", true},
		{"node", "24.24.0", false},
		{"*", "24.24.0", false},
		{"20.x", "20.20.2", false},
		{"20.20.x", "20.20.2", false},
		{">=18", "24.24.0", false}, // a range prefers the default over the newest
		{">= 18 < 23", "22.24.0", false},
		{">24", "26.15.1", false},
		{"<=20", "20.20.2", false},
		{"<20", "18.20.8", false},
		{"<20.0.0 || >=26", "26.15.1", false},
		{"^20.9.0 || >=27", "20.20.2", false},
		{"^20.19.0 || ^22.12.0 || >=24.0.0", "24.24.0", false}, // Vite's
		{"~22.4", "22.4.1", false},
		{"^22.30", "24.24.0", true},
		{"18 - 20", "20.20.2", false},
		{"18.0.0 - 20.1", "18.20.8", false},
		{"v20.20.2-rc.1", "20.20.2", false},
		{"iojs", "24.24.0", true},
		{"$(calc)", "24.24.0", true},
	}
	for _, c := range cases {
		got := Choose(c.want, "", "", installed, "24.24.0")
		if c.want == "" {
			got = Choose("", t.TempDir(), "", installed, "24.24.0")
		}
		if got.Version != c.version || got.Missing != c.missing {
			t.Errorf("%q: %+v, want %s (missing %v)", c.want, got, c.version, c.missing)
		}
	}
}

func TestWanted(t *testing.T) {
	root := t.TempDir()
	put := func(name, body string) {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	site := filepath.Join(root, "site")
	put(".nvmrc", "10") // above the site: never read
	put("site/package.json", `{"name": "x"}`)
	check := func(dir, want, from string) {
		t.Helper()
		if w, f := Wanted(filepath.Join(site, dir), site); w != want || f != from {
			t.Errorf("%q: %q from %q, want %q from %q", dir, w, f, want, from)
		}
	}
	check("", "", "")
	put("site/package.json", "\xef\xbb\xbf"+`{"engines": {"node": ">=18", "npm": "9"}}`)
	check("resources/js", ">=18", "package.json")
	put("site/.node-version", "\r\n20.1.0\r\n")
	check("", "20.1.0", ".node-version")
	put("site/.nvmrc", "# ours\nlts/jod # until spring\n")
	check("", "lts/jod", ".nvmrc")
	put("site/admin/package.json", `{"engines": {"node": "24"}}`)
	check("admin/src", "24", "package.json") // the nearest folder wins
	put("site/admin/package.json", `{"engines": "node 24"}`)
	check("admin/src", "lts/jod", ".nvmrc")
	if c := Choose("18", site, site, installed, "24.24.0"); c.Version != "18.20.8" || c.From != ".kiln.toml" {
		t.Errorf("the site's own setting: %+v", c)
	}
}
