// Package fetch guards large downloads: one that stalls, or that sends far
// more than it should, ends with an error instead of hanging or filling the disk.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// Stall is how long a download may go without a single byte.
var Stall = 60 * time.Second

// Ceiling caps a download whose size isn't known.
const Ceiling = 1 << 30

// ErrStalled means nothing arrived for Stall.
var ErrStalled = errors.New("the download stopped: nothing arrived for a minute. Check the connection and try again")

// Watch times one download. Make the request with Ctx and read its body
// through Reader: when nothing arrives for Stall, both end with ErrStalled.
type Watch struct {
	Ctx    context.Context
	cancel context.CancelCauseFunc
	timer  *time.Timer
}

// Start begins timing; the wait for the first response counts too. Call Stop when done.
func Start(ctx context.Context) *Watch {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Watch{Ctx: ctx, cancel: cancel, timer: time.AfterFunc(Stall, func() { cancel(ErrStalled) })}
}

// Stop releases the watch.
func (w *Watch) Stop() {
	w.timer.Stop()
	w.cancel(nil)
}

// Err is err, or why the watch ended the download when it did.
func (w *Watch) Err(err error) error {
	if err != nil && errors.Is(context.Cause(w.Ctx), ErrStalled) {
		return ErrStalled
	}
	return err
}

// Limit is the most bytes to accept for a download of the expected size (0
// when unknown): a little over it, since the checksum decides in the end.
func Limit(expected int64) int64 {
	if expected <= 0 {
		return Ceiling
	}
	return expected + expected/10 + 1<<20
}

// Reader reads r, restarting the stall timer with every byte that arrives and
// failing once more than limit bytes have.
func (w *Watch) Reader(r io.Reader, limit int64) io.Reader { return &reader{w, r, limit, limit} }

type reader struct {
	w           *Watch
	r           io.Reader
	left, limit int64
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if n > 0 {
		r.w.timer.Reset(Stall)
		if r.left -= int64(n); r.left < 0 {
			return 0, fmt.Errorf("the server sent more than the %d MB expected, so the download was stopped", r.limit>>20)
		}
	}
	if err != nil && err != io.EOF {
		err = r.w.Err(err)
	}
	return n, err
}
