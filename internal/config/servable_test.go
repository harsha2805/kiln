package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestServable(t *testing.T) {
	root := t.TempDir()
	toml := filepath.Join(root, FileName)
	os.WriteFile(toml, []byte("www = \"www\"\n"), 0o644)
	if err := AddProject(root, "x", `C:\a$b`); err == nil {
		t.Error("a folder with $ was added")
	}
	if err := AddProject(root, "x", `C:\ab`); err != nil {
		t.Error(err)
	}
	os.WriteFile(toml, []byte("www = \"C:/w$w\"\n"), 0o644)
	if _, err := Load(root); err == nil {
		t.Error("a www folder with $ was accepted")
	}
}

func TestNodeVersions(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, FileName), []byte("www = \"www\"\n"), 0o644)
	if err := SetKey(root, "node", "default", `"22"`); err != nil {
		t.Fatal(err)
	}
	if c, err := Load(root); err != nil || c.Node.Default != "22" {
		t.Errorf("%+v %v", c.Node, err)
	}
	if err := SetKey(root, "node", "default", `"lts"`); err == nil {
		t.Error("node.default took a name")
	}
	os.WriteFile(filepath.Join(root, SiteFileName), []byte("node = \"../x\"\n"), 0o644)
	if _, _, err := LoadSite(root); err == nil {
		t.Error(".kiln.toml took a bad node version")
	}
}
