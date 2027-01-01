package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harsha2805/kiln/internal/shim"
)

func TestOtherNode(t *testing.T) {
	root := t.TempDir()
	put := func(p, body string) string {
		p = filepath.Join(root, p)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	put(`shims\node.exe`, shim.Marker)
	put(`shims\npm.exe`, shim.Marker)
	node := put(`nodejs\node.exe`, "MZ node")
	cli := put(`nodejs\node_modules\npm\bin\npm-cli.js`, "")
	put(`nodejs\npm.cmd`, "")
	yarnish := put(`other\npm.cmd`, "")
	path := strings.Join([]string{filepath.Join(root, "shims"), filepath.Join(root, "nodejs")}, ";")

	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
	if exe, pre, ok := otherNode("node", path); !ok || exe != node || pre != nil {
		t.Errorf("node: %s %v %v", exe, pre, ok)
	}
	if exe, pre, ok := otherNode("npm", path); !ok || exe != node || len(pre) != 1 || pre[0] != cli {
		t.Errorf("npm: %s %v %v", exe, pre, ok)
	}
	newer := put(`appdata\npm\node_modules\npm\bin\npm-cli.js`, "")
	put(`nodejs\node_modules\npm\npmrc`, `prefix=${APPDATA}\npm`)
	if _, pre, _ := otherNode("npm", path); len(pre) != 1 || pre[0] != newer {
		t.Errorf("an npm upgraded in APPDATA wasn't used: %v", pre)
	}
	if exe, _, ok := otherNode("npm", filepath.Join(root, "other")); !ok || exe != yarnish {
		t.Errorf("npm.cmd alone: %s %v", exe, ok)
	}
	if _, _, ok := otherNode("node", filepath.Join(root, "shims")); ok {
		t.Error("kiln's own shim must never count as another Node.js")
	}
}

// The built program, under every name: kiln must read its protocol, and two
// copies of it on PATH must not start each other without end.
func TestBuiltShim(t *testing.T) {
	a, b, home := t.TempDir(), t.TempDir(), t.TempDir()
	php := filepath.Join(a, "php.exe")
	if out, err := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", php, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if got := shim.FileProtocol(php); got != shim.Protocol {
		t.Errorf("kiln reads protocol %d from the shim, want %d", got, shim.Protocol)
	}
	if err := shim.SyncNode(a, true); err != nil {
		t.Fatal(err)
	}
	node := filepath.Join(a, "node.exe")
	if !isShim(node) {
		t.Error("the shim doesn't know its own copy")
	}
	shim.ReplaceFile(node, filepath.Join(b, "node.exe"))
	run := func(extra ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, node, "-v")
		cmd.Dir = home
		cmd.Env = append(setEnv(os.Environ(), "PATH", strings.Join(append([]string{a, b}, extra...), ";")), "KILN_APPDATA="+home, "KILN_ROOT=")
		out, _ := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatal("the shims keep starting each other")
		}
		return string(out)
	}
	if out := run(); !strings.Contains(out, "no Node.js installed") {
		t.Errorf("only shims on PATH: %q", out)
	}
	// A copy it can't recognise: the second guard stops it after one step.
	odd, err := os.ReadFile(node)
	if err != nil {
		t.Fatal(err)
	}
	c := t.TempDir()
	os.WriteFile(filepath.Join(c, "node.exe"), []byte(strings.ReplaceAll(string(odd), "kiln-shim-protocol:", "kiln-shim-prot0col:")), 0o755)
	if out := run(c); !strings.Contains(out, "besides kiln's own commands") {
		t.Errorf("an unknown copy: %q", out)
	}
}
