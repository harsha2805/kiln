package winproc

import (
	"debug/pe"
	"fmt"
	"strconv"
	"strings"
)

// VCRedistURL is Microsoft's permanent link to the newest Visual C++ v14 x64
// runtime (the one installer covers Visual Studio 2015 through 2026).
const VCRedistURL = "https://aka.ms/vc14/vc_redist.x64.exe"

// LinkerVersion reads the linker version from an executable's PE header:
// 14.51 for a build made with Visual Studio 2026, 14.44 for a late VS 2022.
func LinkerVersion(exe string) (major, minor int, err error) {
	f, err := pe.Open(exe)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	switch h := f.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		return int(h.MajorLinkerVersion), int(h.MinorLinkerVersion), nil
	case *pe.OptionalHeader32:
		return int(h.MajorLinkerVersion), int(h.MinorLinkerVersion), nil
	}
	return 0, 0, fmt.Errorf("%s: no optional header", exe)
}

// RuntimeFloor is the oldest Visual C++ runtime a build linked with
// major.minor is expected to run on: the first runtime of that toolset's
// release line ("14.50" for 14.51, "14.40" for 14.44). Microsoft only
// promises a runtime at least as new as the toolset; within one line the
// runtime has stayed compatible, while crossing lines (14.3x to 14.4x, 14.4x
// to 14.5x) breaks programs.
func RuntimeFloor(major, minor int) string {
	return fmt.Sprintf("%d.%d", major, minor/10*10)
}

// RuntimeTooOld reports whether the installed runtime version have
// ("14.38.33135") is older than floor ("14.50"). An unknown version
// (empty, or unparsable) is never too old: missing runtimes are reported on
// their own.
func RuntimeTooOld(have, floor string) bool {
	h, ok1 := majorMinor(have)
	f, ok2 := majorMinor(floor)
	if !ok1 || !ok2 {
		return false
	}
	return h[0] < f[0] || h[0] == f[0] && h[1] < f[1]
}

func majorMinor(v string) ([2]int, bool) {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return [2]int{}, false
	}
	a, err1 := strconv.Atoi(parts[0])
	b, err2 := strconv.Atoi(parts[1])
	return [2]int{a, b}, err1 == nil && err2 == nil
}

// RuntimeWarning says why exe may not start on this PC, or "" when its
// runtime is new enough (or either version can't be read).
func RuntimeWarning(exe string) string {
	have, ok := VCRuntime()
	if !ok || have == "" {
		return ""
	}
	major, minor, err := LinkerVersion(exe)
	if err != nil {
		return ""
	}
	floor := RuntimeFloor(major, minor)
	if !RuntimeTooOld(have, floor) {
		return ""
	}
	return fmt.Sprintf("needs Microsoft's Visual C++ runtime %s or newer, and this PC has %s, so it may not start. "+
		"Install the newest one from %s, then restart kiln", floor, have, VCRedistURL)
}
