package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsha2805/kiln/internal/model"
	"github.com/harsha2805/kiln/internal/packages"
	"github.com/harsha2805/kiln/internal/phpini"
	"github.com/harsha2805/kiln/internal/render"
)

// xdebugDefaults are written when Xdebug is turned on, unless php.ini
// already sets them: step debugging, only when a request asks for it
// (XDEBUG_TRIGGER, the browser extension's cookie, or XDEBUG_SESSION in a
// terminal). "yes" would make every request try to reach an IDE, and on
// Windows a refused connection to 9003 stalls each one.
var xdebugDefaults = [][2]string{
	{"xdebug.mode", "debug"},
	{"xdebug.start_with_request", "trigger"},
}

// XdebugStatus is Xdebug on one PHP version, as the app and CLI show it.
type XdebugStatus struct {
	PHP string `json:"php"` // "8.4"
	// Available: kiln can download Xdebug for this version (an NTS build in
	// kiln's bin with a catalog build for its minor), or it's already there.
	Available bool          `json:"available"`
	Installed bool          `json:"installed"` // php_xdebug.dll is in its ext folder
	Version   string        `json:"version,omitempty"`
	On        *model.Xdebug `json:"on,omitempty"` // its settings, when php.ini loads it
}

// XdebugOf lists Xdebug's state for every PHP version st runs.
func XdebugOf(root string, st *model.Stack) []XdebugStatus {
	cat, _ := packages.Default()
	var out []XdebugStatus
	for _, p := range st.PHP {
		s := XdebugStatus{PHP: p.Key, On: p.Xdebug}
		s.Installed = exists(filepath.Join(p.ExtDir, "php_xdebug.dll"))
		if x, err := cat.FindExtension("xdebug", p.Key); err == nil {
			s.Version = x.Version
			s.Available = s.Installed || ownBuild(root, p) && !p.TS
		} else {
			s.Available = s.Installed
		}
		out = append(out, s)
	}
	return out
}

// ownBuild reports whether p is a PHP kiln installed (under root\bin); it
// leaves builds in other paths.bin folders alone.
func ownBuild(root string, p *model.PHPPool) bool {
	bin := strings.ToLower(filepath.Join(root, "bin")) + string(filepath.Separator)
	return strings.HasPrefix(strings.ToLower(p.Build.Dir), bin)
}

// SetXdebug turns Xdebug on or off for PHP version key. Turning it on
// downloads the DLL the first time (checked against the catalog's SHA-256),
// adds zend_extension=xdebug to that version's php.ini with kiln's settings
// for any it doesn't set yet, and reloads the running stack. Off comments
// the line out; the DLL and the settings stay for next time.
func SetXdebug(ctx context.Context, root, key string, on bool, progress ExtProgress) error {
	p, err := phpPool(ctx, root, key)
	if err != nil {
		return err
	}
	text, _ := render.UserINI(p)
	if on {
		if err := fetchXdebug(ctx, root, p, progress); err != nil {
			return err
		}
		text = phpini.Enable(text, "xdebug", true)
		for _, kv := range xdebugDefaults {
			if _, ok := phpini.Value(text, kv[0]); !ok {
				text = phpini.Set(text, kv[0], kv[1])
			}
		}
	} else {
		text = phpini.DisableZend(text, "xdebug")
	}
	if err := render.WriteUserINI(p, text); err != nil {
		return err
	}
	return reloadIfRunning(ctx, root)
}

func fetchXdebug(ctx context.Context, root string, p *model.PHPPool, progress ExtProgress) error {
	if exists(filepath.Join(p.ExtDir, "php_xdebug.dll")) {
		return nil
	}
	if p.TS {
		return fmt.Errorf("PHP %s is a thread-safe build; kiln's Xdebug downloads are for the NTS builds it installs", p.Key)
	}
	if !ownBuild(root, p) {
		return fmt.Errorf("PHP %s in %s isn't one kiln installed, so kiln won't add files to it; put php_xdebug.dll in %s yourself", p.Key, p.Build.Dir, p.ExtDir)
	}
	cat, err := packages.Default()
	if err != nil {
		return err
	}
	x, err := cat.FindExtension("xdebug", p.Key)
	if err != nil {
		return err
	}
	_, err = packages.InstallExtension(ctx, p.ExtDir, x, func(done, total int64) {
		if progress != nil {
			progress(x, done, total)
		}
	})
	if errors.Is(err, packages.ErrInstalled) {
		return nil
	}
	return err
}

// XdebugNeedsDownload reports whether turning Xdebug on for key downloads it.
func XdebugNeedsDownload(ctx context.Context, root, key string) bool {
	p, err := phpPool(ctx, root, key)
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(p.ExtDir, "php_xdebug.dll"))
	return err != nil
}
