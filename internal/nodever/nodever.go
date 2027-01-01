// Package nodever works out which Node.js a folder asks for, and which
// installed version answers that. It reads the files other Node version
// managers and npm use: .nvmrc, .node-version and package.json's engines.
//
// kiln's node shim links it, so it uses the standard library only.
package nodever

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Choice is the Node.js for a folder.
type Choice struct {
	Version string `json:"version"` // the installed version it runs, "24.24.0"
	Want    string `json:"want"`    // what was asked for: "20", ">=18 <23", "lts/*"; "" for nothing
	From    string `json:"from"`    // where: ".kiln.toml", ".nvmrc", ".node-version", "package.json"; "" for nothing
	Missing bool   `json:"missing"` // no installed version fits Want, so Version is the default
}

// Choose picks from installed (newest first) for dir, a folder in the site at
// root. pin, the site's own setting in .kiln.toml, comes before the files. def
// is used when nothing is asked for, or nothing installed fits, and is
// preferred when it fits a range.
func Choose(pin, dir, root string, installed []string, def string) Choice {
	c := Choice{Version: def, Want: pin, From: ".kiln.toml"}
	if pin == "" {
		c.Want, c.From = Wanted(dir, root)
	}
	if c.Want == "" {
		return c
	}
	fits, ok := Parse(c.Want)
	if !ok {
		c.Missing = true
		return c
	}
	if v, ok := parts(def); ok && fits(v) {
		return c
	}
	for _, s := range installed {
		if v, ok := parts(s); ok && fits(v) {
			c.Version = s
			return c
		}
	}
	c.Missing = true
	return c
}

// Wanted is the version named nearest to dir, looking up as far as root, and
// the file that names it. In one folder .nvmrc comes before .node-version,
// and both before package.json, which usually gives a wide range.
func Wanted(dir, root string) (want, from string) {
	root = filepath.Clean(root)
	for d := filepath.Clean(dir); ; d = filepath.Dir(d) {
		for _, f := range []string{".nvmrc", ".node-version"} {
			if v := firstLine(read(filepath.Join(d, f), 4<<10)); v != "" {
				return v, f
			}
		}
		var pkg struct {
			Engines struct {
				Node string `json:"node"`
			} `json:"engines"`
		}
		if json.Unmarshal(read(filepath.Join(d, "package.json"), 1<<20), &pkg) == nil {
			if v := strings.TrimSpace(pkg.Engines.Node); v != "" && len(v) < 200 {
				return v, "package.json"
			}
		}
		if strings.EqualFold(d, root) || filepath.Dir(d) == d {
			return "", ""
		}
	}
}

func read(path string, limit int64) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, limit))
	return []byte(strings.TrimPrefix(string(b), "\xef\xbb\xbf"))
}

// firstLine is the first line that isn't empty or a comment.
func firstLine(b []byte) string {
	for l := range strings.Lines(string(b)) {
		l, _, _ = strings.Cut(l, "#")
		if l = strings.TrimSpace(l); l != "" && len(l) < 200 {
			return l
		}
	}
	return ""
}

// ltsLines are the release lines that became long-term support, by codename.
var ltsLines = map[string]int{
	"argon": 4, "boron": 6, "carbon": 8, "dubnium": 10, "erbium": 12, "fermium": 14,
	"gallium": 16, "hydrogen": 18, "iron": 20, "jod": 22, "krypton": 24, "lithium": 26,
}

type version = [3]int

// Parse reads what those files can hold: a version ("22", "v22.4", "22.4.1"),
// an alias ("lts/*", "lts/jod", "node") or an npm range (">=18 <23 || ^24.1").
func Parse(s string) (fits func(version) bool, ok bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "node", "latest", "current", "stable":
		return func(version) bool { return true }, true
	}
	if name, isLTS := strings.CutPrefix(s, "lts"); isLTS {
		name = strings.TrimPrefix(name, "/")
		if name == "" || name == "*" {
			return func(v version) bool {
				for _, major := range ltsLines {
					if v[0] == major {
						return true
					}
				}
				return false
			}, true
		}
		major, ok := ltsLines[name]
		return func(v version) bool { return v[0] == major }, ok
	}
	var any []func(version) bool
	for alt := range strings.SplitSeq(s, "||") {
		f, ok := parseAll(alt)
		if !ok {
			return nil, false
		}
		any = append(any, f)
	}
	return func(v version) bool {
		for _, f := range any {
			if f(v) {
				return true
			}
		}
		return false
	}, true
}

var (
	hyphenRe = regexp.MustCompile(`^\s*(\S+)\s+-\s+(\S+)\s*$`)
	opGapRe  = regexp.MustCompile(`([<>=^~])\s+`)
	partRe   = regexp.MustCompile(`^(>=|<=|>|<|=|\^|~>?)?v?(\d+|[x*])(?:\.(\d+|[x*]))?(?:\.(\d+|[x*]))?(?:[-+][0-9a-z.+-]+)?$`)
)

// parseAll reads comparators that must all hold: ">=18 <23", "18 - 20", "^22.1".
func parseAll(s string) (func(version) bool, bool) {
	if m := hyphenRe.FindStringSubmatch(s); m != nil {
		s = ">=" + m[1] + " <=" + m[2]
	}
	var all []func(version) bool
	for _, t := range strings.Fields(opGapRe.ReplaceAllString(s, "$1")) {
		f, ok := parseOne(t)
		if !ok {
			return nil, false
		}
		all = append(all, f)
	}
	return func(v version) bool {
		for _, f := range all {
			if !f(v) {
				return false
			}
		}
		return true
	}, true
}

func parseOne(t string) (func(version) bool, bool) {
	m := partRe.FindStringSubmatch(t)
	if m == nil {
		return nil, false
	}
	var lo version
	n := 0 // how many parts are numbers: "22.x" has one
	for ; n < 3; n++ {
		p, err := strconv.Atoi(m[n+2])
		if err != nil {
			break // x, * or left out
		}
		lo[n] = p
	}
	// next is the first version after every one that starts with lo's first k parts.
	next := func(k int) version {
		if k <= 0 {
			return version{1 << 30}
		}
		v := lo
		v[k-1]++
		for i := k; i < 3; i++ {
			v[i] = 0
		}
		return v
	}
	between := func(a, b version) func(version) bool {
		return func(v version) bool { return !less(v, a) && less(v, b) }
	}
	switch m[1] {
	case ">=":
		return func(v version) bool { return !less(v, lo) }, true
	case ">":
		return func(v version) bool { return !less(v, next(n)) }, true
	case "<":
		return func(v version) bool { return less(v, lo) }, true
	case "<=":
		return func(v version) bool { return less(v, next(n)) }, true
	case "^": // the same major; Node has no 0.x worth a special case
		return between(lo, next(min(n, 1))), true
	case "~", "~>":
		return between(lo, next(min(n, 2))), true
	}
	return between(lo, next(n)), true
}

func less(a, b version) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func parts(s string) (version, bool) {
	var v version
	p := strings.Split(s, ".")
	if len(p) != 3 {
		return v, false
	}
	for i := range v {
		n, err := strconv.Atoi(p[i])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}
