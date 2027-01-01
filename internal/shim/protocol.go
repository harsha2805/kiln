package shim

import (
	"bytes"
	"os"
	"strconv"
	"sync"
	"time"
)

// Protocol is what the shims do, as far as the administrators-only copy on
// the system PATH is concerned. That copy needs administrator approval to
// replace, and every release rebuilds the shims, so kiln compares this number
// rather than the files: bump it (and Marker) only when a change to
// cmd/php-shim, or to what it reads (the shim map, app.json's root and
// trusted list), has to reach that copy. Releases that leave it alone don't
// ask for approval again.
const Protocol = 1

// Marker is how the shim binary carries Protocol; php-shim prints it, which
// keeps it in the binary.
const Marker = markerPrefix + "1"

const markerPrefix = "kiln-shim-protocol:"

// legacyMark is in every shim from kiln 2.0 to 2.2, which predate the
// marker and do what Protocol 1 does; devstack 1.x shims read DEVSTACK_ROOT.
const legacyMark = "KILN_ROOT"

var protoCache = struct {
	sync.Mutex
	m map[string]protoEntry
}{m: map[string]protoEntry{}}

type protoEntry struct {
	size  int64
	mod   time.Time
	proto int
}

// FileProtocol is the Protocol of the shim binary at path: 0 for one that
// isn't kiln's or is too old, -1 when it can't be read. The answer is kept
// until the file changes, since the dashboard asks every few seconds.
func FileProtocol(path string) int {
	fi, err := os.Stat(path)
	if err != nil {
		return -1
	}
	protoCache.Lock()
	e, ok := protoCache.m[path]
	protoCache.Unlock()
	if ok && e.size == fi.Size() && e.mod.Equal(fi.ModTime()) {
		return e.proto
	}
	if fi.Size() > 64<<20 {
		return 0
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return -1
	}
	p := protocolOf(b)
	protoCache.Lock()
	protoCache.m[path] = protoEntry{fi.Size(), fi.ModTime(), p}
	protoCache.Unlock()
	return p
}

func protocolOf(b []byte) int {
	marked := false
	for {
		i := bytes.Index(b, []byte(markerPrefix))
		if i < 0 {
			break
		}
		marked = true
		rest := b[i+len(markerPrefix):]
		n := 0
		for n < len(rest) && n < 6 && rest[n] >= '0' && rest[n] <= '9' {
			n++
		}
		if p, err := strconv.Atoi(string(rest[:n])); err == nil {
			return p
		}
		b = rest // the bare prefix, without a number: look further
	}
	if marked {
		return 0
	}
	if bytes.Contains(b, []byte(legacyMark)) {
		return 1
	}
	return 0
}
