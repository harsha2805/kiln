package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsha2805/kiln/internal/control"
	"github.com/harsha2805/kiln/internal/shim"
)

// cmdShims reports or fixes whether `php` and `composer` in terminals run
// kiln's shims, which pick each site's PHP.
func cmdShims(ctx context.Context, e *env, args []string) error {
	if len(args) == 2 && args[0] == "fix-system" {
		// Run as administrator by FixShimPath. The shims beside this
		// kiln.exe are copied; the argument only has to agree.
		dir := shim.Dir()
		if dir == "" || !strings.EqualFold(filepath.Clean(args[1]), dir) {
			return fmt.Errorf("fix-system: %s isn't this kiln's shims folder", args[1])
		}
		return control.InstallSystemShims(dir)
	}
	if len(args) == 1 && args[0] == "remove-system" {
		// Run as administrator by the uninstaller.
		return control.RemoveSystemShims()
	}
	if len(args) > 1 || (len(args) == 1 && args[0] != "status" && args[0] != "fix") {
		return usageError{"expected status or fix"}
	}
	s, ok := control.ShimStatus()
	if !ok {
		return fmt.Errorf("this kiln.exe has no shims folder next to it; install kiln with its installer")
	}
	if len(args) == 1 && args[0] == "fix" && !s.OK() {
		if s.NeedsAdmin() {
			fmt.Fprintln(e.stdout, "This changes the system PATH, so Windows will ask for administrator approval once.")
		}
		if err := control.FixShimPath(); err != nil {
			return err
		}
		s, _ = control.ShimStatus()
	}
	fmt.Fprintf(e.stdout, "shims   %s\n", s.Dir)
	if !s.OK() {
		fmt.Fprintf(e.stdout, "\n%s\nRun `kiln shims fix` to put kiln's php and composer first.\n", s.Problem())
		return nil
	}
	fmt.Fprintln(e.stdout, "first on PATH: php and composer in new terminals run each site's PHP.")
	if root, err := e.root(); err == nil {
		if m, err := shim.Load(root); err == nil {
			cwd, _ := os.Getwd()
			if b, site, err := m.Pick(cwd, os.Getenv("KILN_PHP")); err == nil {
				where := "outside every site: the default PHP"
				if site != nil {
					where = "site " + site.Name
				}
				fmt.Fprintf(e.stdout, "here    PHP %s (%s)\n", b.Version, where)
			}
			if b, site, c, err := m.PickNode(cwd, os.Getenv("KILN_NODE")); err == nil && site != nil {
				from := "the default"
				if c.Missing {
					from = fmt.Sprintf("the default; %s asks for %s, which isn't installed", c.From, c.Want)
				} else if c.From != "" {
					from = "from " + c.From
				}
				fmt.Fprintf(e.stdout, "        Node.js %s (%s)\n", b.Version, from)
			}
		}
	}
	return nil
}

// cmdTerminal opens a terminal in a site's folder, where php and composer run
// the site's PHP.
func cmdTerminal(ctx context.Context, e *env, args []string) error {
	if len(args) != 1 {
		return usageError{"usage: terminal SITE"}
	}
	root, err := e.root()
	if err != nil {
		return err
	}
	return control.OpenTerminal(root, args[0])
}
