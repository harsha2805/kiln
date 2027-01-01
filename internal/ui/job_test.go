package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func post(t *testing.T, s *Server, path, body string) int {
	t.Helper()
	return do(t, s, "POST", path, func(r *http.Request) {
		r.Header.Set("X-Token", s.token)
		r.Header.Set("X-Kiln", "1")
		r.Body = io.NopCloser(strings.NewReader(body))
	}).Code
}

func TestCancelJob(t *testing.T) {
	s := testServer(t)
	if code := post(t, s, "/api/job/cancel", "{}"); code != http.StatusConflict {
		t.Errorf("no job: %d", code)
	}
	ready, past := make(chan bool), make(chan bool, 1)
	s.startJob(discardWriter{}, "Downloading", func(ctx context.Context, j *Job) error {
		ready <- true
		<-ready
		s.cancellable(ctx, j, true)
		ready <- true
		<-ctx.Done()
		past <- s.cancellable(ctx, j, false)
		return ctx.Err()
	})
	<-ready
	if code := post(t, s, "/api/job/cancel", "{}"); code != http.StatusConflict {
		t.Errorf("a job that can't be cancelled yet: %d", code)
	}
	ready <- true
	<-ready
	if code := post(t, s, "/api/job/cancel", "{}"); code != http.StatusOK {
		t.Errorf("cancel: %d", code)
	}
	if <-past {
		t.Error("the job could go on after it was cancelled")
	}
	for range 100 {
		s.mu.Lock()
		gone := s.job == nil
		s.mu.Unlock()
		if gone {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the cancelled job is still shown")
}

func TestRequestLimits(t *testing.T) {
	s := testServer(t)
	if code := post(t, s, "/api/settings", `{"x":"`+strings.Repeat("a", 2<<20)+`"}`); code != http.StatusBadRequest {
		t.Errorf("a 2 MB request: %d", code)
	}
	if code := post(t, s, "/api/site/php", `{"slug":"x","php":"8.3\"\nx=\"1"}`); code != http.StatusBadRequest {
		t.Errorf("a PHP version with a line break: %d", code)
	}
}

func TestFeedbackURL(t *testing.T) {
	s := &Server{Version: "2.4.0"}
	u := s.feedbackURL("bug")
	if !strings.HasPrefix(u, "https://kiln.holostack.in/feedback?") || !strings.Contains(u, "kiln=2.4.0") || !strings.Contains(u, "type=bug") {
		t.Error(u)
	}
	if u := s.feedbackURL("&evil=1"); strings.Contains(u, "evil") {
		t.Error(u)
	}
}
