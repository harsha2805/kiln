package shim

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsha2805/kiln/internal/nodever"
)

// NodeBuild is one Node.js version kiln installed.
type NodeBuild struct {
	Version string `json:"version"` // "24.24.0"
	Exe     string `json:"exe"`     // node.exe; npm is in node_modules\npm beside it
}

// NodeNames are the commands kiln adds to the shims folder once it has a
// Node.js: the same program as php.exe, under these names. Without one they
// aren't there, so a Node installed some other way is left alone.
var NodeNames = []string{"node.exe", "npm.exe", "npx.exe"}

// PickNode returns the Node.js for a command started in dir: in a site, the
// version it asks for (see nodever), else the default. force ("22", from
// KILN_NODE) wins. site is nil outside every site.
func (m Map) PickNode(dir, force string) (NodeBuild, *Site, nodever.Choice, error) {
	if len(m.Node) == 0 {
		return NodeBuild{}, nil, nodever.Choice{}, errors.New("kiln has no Node.js installed; add one on the Node.js page of the kiln app")
	}
	var installed []string
	for _, b := range m.Node {
		installed = append(installed, b.Version)
	}
	c := nodever.Choice{Version: m.NodeDefault}
	var site *Site
	if force != "" {
		if c = nodever.Choose(force, "", "", installed, m.NodeDefault); c.Missing {
			return NodeBuild{}, nil, c, fmt.Errorf("KILN_NODE=%s, but kiln has Node.js %s", force, strings.Join(installed, ", "))
		}
	} else if site = m.siteOf(dir); site != nil {
		root := site.Dir
		if !within(filepath.Clean(dir), root) {
			root = dir // reached through a link: look from here up, as far as the same folder
			for d := filepath.Clean(dir); ; d = filepath.Dir(d) {
				if sameFolder(d, site.Dir) {
					root = d
					break
				}
				if filepath.Dir(d) == d {
					break
				}
			}
		}
		c = nodever.Choose(site.Node, dir, root, installed, m.NodeDefault)
	}
	for _, b := range m.Node {
		if b.Version == c.Version {
			return b, site, c, nil
		}
	}
	return m.Node[0], site, c, nil
}

func sameFolder(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}

// SyncNode adds the Node.js commands to the shims folder dir, or takes them
// out when want is false. They are copies of php.exe there, replaced when an
// update brought a newer one.
func SyncNode(dir string, want bool) error {
	if dir == "" {
		return nil
	}
	src := filepath.Join(dir, "php.exe")
	si, err := os.Stat(src)
	if err != nil {
		return err
	}
	var errs []error
	for _, n := range NodeNames {
		p := filepath.Join(dir, n)
		fi, err := os.Stat(p)
		switch {
		case !want && err == nil:
			errs = append(errs, os.Remove(p))
		case want && (err != nil || fi.Size() != si.Size() || !fi.ModTime().Equal(si.ModTime())):
			errs = append(errs, ReplaceFile(src, p))
		}
	}
	return errors.Join(errs...)
}

// ReplaceFile copies src over dst, keeping src's modification time. A dst
// that is running (a php command in a terminal) is renamed out of the way
// first; Windows allows that, not overwriting it.
func ReplaceFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	tmp := dst + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chtimes(tmp, fi.ModTime(), fi.ModTime())
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	old := dst + ".old"
	os.Remove(old)
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, old); err != nil {
			os.Remove(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	os.Remove(old) // fails while it runs; the next copy removes it
	return nil
}
