package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/harsha2805/kiln/internal/appconf"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("KILN_APPDATA", t.TempDir())
	s := &Server{Version: "test"}
	if _, err := s.Listen(); err != nil {
		t.Fatal(err)
	}
	return s
}

func do(t *testing.T, s *Server, method, path string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "http://"+s.addr+path, strings.NewReader("{}"))
	req.Host = s.addr
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	return rec
}

func TestAPIGuard(t *testing.T) {
	s := testServer(t)
	withToken := func(r *http.Request) { r.Header.Set("X-Token", s.token) }

	if rec := do(t, s, "GET", "/api/state", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: got %d, want 401", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/state", func(r *http.Request) { r.Header.Set("X-Token", "wrong") }); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong token: got %d, want 401", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/state", func(r *http.Request) { withToken(r); r.Host = "evil.example:80" }); rec.Code != http.StatusForbidden {
		t.Errorf("DNS-rebound host: got %d, want 403", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/stop", withToken); rec.Code != http.StatusForbidden {
		t.Errorf("POST without X-Kiln: got %d, want 403", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/state", withToken); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"needs_setup":true`) {
		t.Errorf("authorized state: %d %s", rec.Code, rec.Body.String())
	}
}

func TestTokenLoginSetsCookie(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, "GET", "/?t="+s.token, nil)
	if rec.Code != http.StatusFound {
		t.Fatalf("login: got %d", rec.Code)
	}
	c := rec.Result().Cookies()
	if len(c) != 1 || c[0].Value != s.token || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie: %+v", c)
	}
	if rec := do(t, s, "GET", "/", func(r *http.Request) { r.AddCookie(c[0]) }); rec.Code != http.StatusOK {
		t.Errorf("page with cookie: %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/", nil); rec.Code != http.StatusForbidden {
		t.Errorf("page without cookie: %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/?t=nope", nil); rec.Code != http.StatusForbidden {
		t.Errorf("bad login token: %d", rec.Code)
	}
}

func TestOpenRefusesArbitraryTargets(t *testing.T) {
	s := testServer(t)
	for _, body := range []string{
		`{"kind":"url","target":"file:///C:/Windows/System32/calc.exe"}`,
		`{"kind":"url","target":"https://example.com/"}`,
		`{"kind":"folder","target":"C:\\Windows"}`,
		`{"kind":"exe","target":"cmd.exe"}`,
	} {
		req := httptest.NewRequest("POST", "http://"+s.addr+"/api/open", strings.NewReader(body))
		req.Header.Set("X-Token", s.token)
		req.Header.Set("X-Kiln", "1")
		rec := httptest.NewRecorder()
		s.routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: got %d, want 403", body, rec.Code)
		}
	}
}

func TestLocalURL(t *testing.T) {
	ok := []string{"http://localhost:8080/", "http://hello.localhost", "http://api.kbs.localhost:8080/x?y", "http://kbs.test/",
		"https://hello.localhost", "https://kbs.test:8443/"}
	bad := []string{"https://evil.com/", "https://hello.localhost.evil.com/", "http://localhost.evil.com/", "http://example.com/?x=.localhost", "file:///C:/x", "javascript:alert(1)",
		"http://a.test:x@evil.example/", "http://a.test@evil.example/", `http://evil.example\@a.test`}
	for _, u := range ok {
		if !localURL(u) {
			t.Errorf("%s should be allowed", u)
		}
	}
	for _, u := range bad {
		if localURL(u) {
			t.Errorf("%s should be refused", u)
		}
	}
}

func TestPasswordLock(t *testing.T) {
	s := testServer(t)
	if s.passwordUnlocked() {
		t.Fatal("the password must start locked: asking Windows is the default")
	}
	s.unlockedUntil = time.Now().Add(time.Minute)
	if !s.passwordUnlocked() {
		t.Error("a recent check should unlock it")
	}
	s.unlockedUntil = time.Now().Add(-time.Second)
	if s.passwordUnlocked() {
		t.Error("the unlock should expire")
	}
	s.settings.SkipPasswordCheck = true
	if !s.passwordUnlocked() {
		t.Error("with the check off it is always unlocked")
	}
}

func TestAppearancePersists(t *testing.T) {
	s := testServer(t)
	var themes []string
	s.OnTheme = func(theme string) { themes = append(themes, theme) }
	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "http://"+s.addr+"/api/settings", strings.NewReader(body))
		req.Host = s.addr
		req.Header.Set("X-Token", s.token)
		req.Header.Set("X-Kiln", "1")
		rec := httptest.NewRecorder()
		s.routes().ServeHTTP(rec, req)
		return rec
	}
	if rec := post(`{"appearance":{"theme":"dark","accent":"blue","density":"compact","hidden":["page:mail","slots","slots"]}}`); rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	// Only the fields sent change; a default is saved as "".
	if rec := post(`{"appearance":{"accent":"orange"}}`); rec.Code != http.StatusOK {
		t.Fatalf("accent: %d %s", rec.Code, rec.Body.String())
	}
	// A colour from the picker is kept, in lower case.
	if rec := post(`{"appearance":{"accent":"#14B8A6"}}`); rec.Code != http.StatusOK {
		t.Fatalf("custom accent: %d %s", rec.Code, rec.Body.String())
	}
	if got, _ := appconf.Load(); got.Appearance.Accent != "#14b8a6" {
		t.Errorf("custom accent saved as %q", got.Appearance.Accent)
	}
	if rec := post(`{"appearance":{"accent":"orange"}}`); rec.Code != http.StatusOK {
		t.Fatalf("accent back: %d %s", rec.Code, rec.Body.String())
	}
	for _, bad := range []string{`{"appearance":{"theme":"neon"}}`, `{"appearance":{"density":"huge"}}`,
		`{"appearance":{"accent":"#12345"}}`, `{"appearance":{"accent":"#12345g"}}`, `{"appearance":{"accent":"red"}}`,
		`{"appearance":{"hidden":["page:settings"]}}`, `{"appearance":{"theme":"light","hidden":["page:sites"]}}`} {
		if rec := post(bad); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", bad, rec.Code)
		}
	}
	got, err := appconf.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := got.Appearance
	if a.Theme != "dark" || a.Accent != "" || a.Density != "compact" || strings.Join(a.Hidden, ",") != "page:mail,slots" {
		t.Errorf("saved appearance: %+v", a)
	}
	if strings.Join(themes, ",") != "dark" {
		t.Errorf("title bar repainted for %q, want just dark", themes)
	}
	rec := do(t, s, "GET", "/api/state", func(r *http.Request) { r.Header.Set("X-Token", s.token) })
	if !strings.Contains(rec.Body.String(), `"appearance":{"theme":"dark","density":"compact","hidden":["page:mail","slots"]}`) {
		t.Errorf("state lacks the appearance: %s", rec.Body.String())
	}
}

func TestColumnWidthsPersist(t *testing.T) {
	s := testServer(t)
	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "http://"+s.addr+"/api/settings", strings.NewReader(body))
		req.Host = s.addr
		req.Header.Set("X-Token", s.token)
		req.Header.Set("X-Kiln", "1")
		rec := httptest.NewRecorder()
		s.routes().ServeHTTP(rec, req)
		return rec
	}
	if rec := post(`{"widths":{"rail":300,"panel":420}}`); rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if rec := post(`{"widths":{"panel":0}}`); rec.Code != http.StatusOK {
		t.Fatalf("reset: %d %s", rec.Code, rec.Body.String())
	}
	for _, bad := range []string{`{"widths":{"nope":300}}`, `{"widths":{"rail":-1}}`} {
		if rec := post(bad); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", bad, rec.Code)
		}
	}
	// A new launch reads them back from app.json.
	got, err := appconf.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Widths) != 1 || got.Widths["rail"] != 300 {
		t.Errorf("saved widths: %v, want map[rail:300]", got.Widths)
	}
	rec := do(t, s, "GET", "/api/state", func(r *http.Request) { r.Header.Set("X-Token", s.token) })
	if !strings.Contains(rec.Body.String(), `"widths":{"rail":300}`) {
		t.Errorf("state lacks the widths: %s", rec.Body.String())
	}
}
