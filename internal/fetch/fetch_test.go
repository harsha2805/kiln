package fetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, ctx context.Context, url string, limit int64) ([]byte, error) {
	t.Helper()
	w := Start(ctx)
	defer w.Stop()
	req, _ := http.NewRequestWithContext(w.Ctx, http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, w.Err(err)
	}
	defer resp.Body.Close()
	return io.ReadAll(w.Reader(resp.Body, limit))
}

func TestStall(t *testing.T) {
	old := Stall
	Stall = 150 * time.Millisecond
	defer func() { Stall = old }()
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" { // slower than Stall in all, but never silent for that long
			for range 8 {
				io.WriteString(w, "x")
				w.(http.Flusher).Flush()
				time.Sleep(40 * time.Millisecond)
			}
			return
		}
		if r.URL.Path == "/body" {
			io.WriteString(w, "x")
			w.(http.Flusher).Flush()
		}
		<-done
	}))
	defer srv.Close()
	defer close(done)
	for _, p := range []string{"/body", "/headers"} {
		if _, err := get(t, t.Context(), srv.URL+p, 100); !errors.Is(err, ErrStalled) {
			t.Errorf("%s: %v, want ErrStalled", p, err)
		}
	}
	if b, err := get(t, t.Context(), srv.URL+"/slow", 100); err != nil || len(b) != 8 {
		t.Errorf("/slow: %q, %v", b, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(30*time.Millisecond, cancel)
	if _, err := get(t, ctx, srv.URL+"/headers", 100); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
}

func TestLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, strings.Repeat("x", 1000))
	}))
	defer srv.Close()
	if b, err := get(t, t.Context(), srv.URL, 1000); err != nil || len(b) != 1000 {
		t.Errorf("at the limit: %d bytes, %v", len(b), err)
	}
	if _, err := get(t, t.Context(), srv.URL, 999); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("over the limit: %v", err)
	}
	if Limit(0) != Ceiling || Limit(100<<20) < 110<<20 {
		t.Error("Limit")
	}
}
