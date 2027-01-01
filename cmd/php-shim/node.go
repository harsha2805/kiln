package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/harsha2805/kiln/internal/shim"
)

// runNode is node, npm or npx. In a kiln site it runs the version the site
// asks for. Anywhere else the Node.js already on this PC comes first, so
// installing one in kiln changes nothing outside the sites.
func runNode(name, cwd, root string, args []string) (int, error) {
	var m shim.Map
	if root != "" {
		m, _ = shim.Load(root) // no map, or no Node in it: the PC's own below
	}
	b, site, c, err := m.PickNode(cwd, os.Getenv("KILN_NODE"))
	if err != nil && len(m.Node) > 0 {
		return 1, err // KILN_NODE names a version that isn't there
	}
	if err != nil || (site == nil && c.From == "") {
		if os.Getenv(passedBy) == strconv.Itoa(os.Getppid()) {
			return 1, errors.New("no Node.js found on PATH besides kiln's own commands")
		}
		if exe, pre, ok := otherNode(name, os.Getenv("PATH")); ok {
			return runCommand(exe, append(pre, args...), setEnv(os.Environ(), passedBy, strconv.Itoa(os.Getpid())))
		}
	}
	if err != nil {
		return 1, err
	}
	if c.Missing {
		fmt.Fprintf(os.Stderr, "kiln: %s asks for Node.js %s, which isn't installed; using %s. Add it on the Node.js page of the kiln app.\n", c.From, c.Want, b.Version)
	}
	dir := filepath.Dir(b.Exe)
	if name != "node" {
		args = append([]string{npmCLI(dir, name)}, args...)
	}
	// Scripts that start node or npm themselves get this one, without going
	// through the shim again.
	path := shim.Prepend(os.Getenv("PATH"), dir)
	code, err := runCommand(b.Exe, args, setEnv(os.Environ(), "PATH", path))
	if err != nil {
		err = fmt.Errorf("running Node.js %s: %w", b.Version, err)
	}
	return code, err
}

// npmCLI is the script npm.cmd (or npx.cmd) in a Node folder runs.
func npmCLI(dir, name string) string {
	return filepath.Join(dir, "node_modules", "npm", "bin", name+"-cli.js")
}

// otherNode finds the node, npm or npx that path has besides kiln's shims, as
// a program and its first arguments. npm.cmd is only a launcher for a script;
// running that script with node directly keeps arguments such as "foo@^1.2"
// away from cmd.exe, which would read the ^.
func otherNode(name, path string) (exe string, pre []string, ok bool) {
	for _, d := range shim.SplitPath(path) {
		if p := filepath.Join(d, name+".exe"); isFile(p) && !isShim(p) {
			return p, nil, true
		}
		if name == "node" {
			continue
		}
		if node, cli := filepath.Join(d, "node.exe"), npmCLI(d, name); isFile(node) && isFile(cli) && !isShim(node) {
			// Node's installer keeps global packages in %APPDATA%\npm, and its
			// npm.cmd prefers an npm upgraded there.
			rc, _ := os.ReadFile(filepath.Join(d, "node_modules", "npm", "npmrc"))
			if newer := npmCLI(filepath.Join(os.Getenv("APPDATA"), "npm"), name); strings.Contains(string(rc), "${APPDATA}") && isFile(newer) {
				cli = newer
			}
			return node, []string{cli}, true
		}
		if p := filepath.Join(d, name+".cmd"); isFile(p) {
			return p, nil, true
		}
	}
	return "", nil, false
}

// isShim reports whether p is one of kiln's shims, in this folder or the
// administrators-only copy. They are a few MB; node.exe is 60 or more.
//
// It looks for shim.Marker without its number, made at run time: with that
// text in the program a second time, as shim.FileProtocol would put it there,
// kiln could no longer read the number from it.
func isShim(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || fi.Size() > 32<<20 {
		return false
	}
	b, err := os.ReadFile(p)
	return err != nil || bytes.Contains(b, []byte(strings.TrimRight(shim.Marker, "0123456789")))
}

// passedBy names the process that handed a command on to another Node.js. A
// shim started by that very process was mistaken for one: it stops there, or
// the two would start each other without end.
const passedBy = "KILN_NODE_PASSED_BY"

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

var errNoStack = errors.New("no stack is set up yet; open the kiln app first")
