package control

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/harsha2805/kiln/internal/shim"
	"github.com/harsha2805/kiln/internal/winproc"
)

// ShimStatus says whether `php` and `composer` in a new terminal run
// kiln's shims. ok is false when this kiln has no shims folder (a
// development build).
func ShimStatus() (s shim.PathStatus, ok bool) {
	dir := shim.Dir()
	if dir == "" {
		return s, false
	}
	system, user := winproc.EnvPaths()
	s = shim.CheckPath(dir, winproc.SystemShimDir(), system, user, len(installedShims(dir)) > len(shimNames))
	if s.System != "" {
		s.Stale = !sameShims(dir, s.System)
	}
	return s, true
}

// FixShimPath puts the shims first on PATH: on the user PATH when nothing on
// the system PATH is in the way, else on the system PATH, which runs
// kiln.exe (beside the shims folder) as administrator, one UAC prompt.
// The system PATH gets an administrators-only copy (InstallSystemShims).
func FixShimPath() error {
	s, ok := ShimStatus()
	if !ok {
		return errors.New("this kiln has no shims folder")
	}
	if s.OK() {
		return nil
	}
	if !s.NeedsAdmin() {
		return winproc.SetUserPath(func(p string) string { return shim.Prepend(p, s.Dir) })
	}
	exe := filepath.Join(filepath.Dir(s.Dir), "kiln.exe")
	if err := winproc.RunElevated(exe, fmt.Sprintf(`shims fix-system "%s"`, s.Dir)); err != nil {
		return err
	}
	if s, _ = ShimStatus(); !s.OK() {
		return errors.New(s.Problem())
	}
	return nil
}

// shimNames are the shim executables, the same program under two names.
var shimNames = []string{"php.exe", "composer.exe"}

// installedShims are shimNames, and the Node.js commands while dir has them
// (see shim.SyncNode).
func installedShims(dir string) []string {
	out := slices.Clone(shimNames)
	for _, n := range shim.NodeNames {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// InstallSystemShims runs as administrator. It copies the shims in src to
// winproc.SystemShimDir, where only administrators can change them, puts that
// folder first on the system PATH and takes src off it.
func InstallSystemShims(src string) error {
	dst := winproc.SystemShimDir()
	if dst == "" {
		return errors.New("can't find the Program Files folder")
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	if err := winproc.ProtectAdminFolder(filepath.Dir(dst)); err != nil {
		return fmt.Errorf("limiting %s to administrators: %w", filepath.Dir(dst), err)
	}
	// Never put a folder on the system PATH that other accounts can write to.
	if who, err := winproc.WritableByOthers(dst); err != nil {
		return err
	} else if who != "" {
		return fmt.Errorf("%s can be changed by %s, so it can't go on the system PATH", dst, who)
	}
	for _, n := range installedShims(src) {
		if err := shim.ReplaceFile(filepath.Join(src, n), filepath.Join(dst, n)); err != nil {
			return err
		}
	}
	return winproc.SetSystemPath(func(p string) string { return shim.Prepend(shim.Remove(p, src), dst) })
}

// RemoveSystemShims runs as administrator when kiln is uninstalled: it
// takes the administrators-only copy off the system PATH and deletes it.
func RemoveSystemShims() error {
	dst := winproc.SystemShimDir()
	if dst == "" {
		return nil
	}
	err := winproc.SetSystemPath(func(p string) string { return shim.Remove(p, dst) })
	os.RemoveAll(filepath.Dir(dst))
	return err
}

// sameShims reports whether the copy in sys does what the shims in dir do:
// the same shim.Protocol. The files differ after every update, and replacing
// the copy takes administrator approval, so a rebuild alone doesn't count.
func sameShims(dir, sys string) bool {
	for _, n := range installedShims(dir) {
		a, b := shim.FileProtocol(filepath.Join(dir, n)), shim.FileProtocol(filepath.Join(sys, n))
		if a < 1 || a != b {
			return false
		}
	}
	return true
}

// OpenTerminal opens PowerShell in site's folder, where php and composer run
// the site's PHP, and says which.
func OpenTerminal(root, site string) error {
	m, err := shim.Load(root)
	if err != nil {
		return err
	}
	var s *shim.Site
	for i := range m.Sites {
		if m.Sites[i].Name == site {
			s = &m.Sites[i]
		}
	}
	if s == nil {
		return fmt.Errorf("no site %q", site)
	}
	php := m.PHP[s.PHP]
	system, user := winproc.EnvPaths()
	path := strings.Join([]string{system, user}, ";")
	if dir := shim.Dir(); dir != "" {
		path = shim.Prepend(path, dir)
	} else {
		// A build without shims: put the site's PHP itself first.
		path = shim.Prepend(path, strings.TrimSuffix(php.Exe, `\php.exe`))
	}
	node := ""
	if b, _, _, err := m.PickNode(s.Dir, ""); err == nil {
		node = fmt.Sprintf(" node, npm and npx run Node.js %s.", b.Version)
		if shim.Dir() == "" {
			path = shim.Prepend(path, filepath.Dir(b.Exe))
		}
		// Where npm installs global commands (see packages.npmPrefix).
		if d := os.Getenv("APPDATA"); d != "" {
			path += ";" + filepath.Join(d, "npm")
		}
	}
	env := append(winproc.Environ(path, "PHPRC", "KILN_PHP", "KILN_NODE"), "PHPRC="+strings.TrimSuffix(php.INI, `\php.ini`))
	startup := fmt.Sprintf(`Write-Host "%s: php and composer here run PHP %s, with kiln's php.ini.%s" -ForegroundColor Cyan`, s.Name, php.Version, node)
	return winproc.OpenTerminal(s.Dir, env, fmt.Sprintf("%s - PHP %s", s.Name, php.Version), startup)
}
