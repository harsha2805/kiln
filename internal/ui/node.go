package ui

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/harsha2805/kiln/internal/control"
	"github.com/harsha2805/kiln/internal/winproc"
)

// nodeView is the Node.js versions terminals can run.
type nodeView struct {
	Versions []string `json:"versions"` // newest first
	Default  string   `json:"default"`
}

// handleNodeDefault picks the Node.js for sites that don't ask for a version.
func (s *Server) handleNodeDefault(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	if err := control.SetDefaultNode(r.Context(), s.root(), req.Version); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	s.syncGuides(r)
	reply(w, nil)
}

// handleSiteNode pins a site to a Node.js version in its .kiln.toml.
func (s *Server) handleSiteNode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug string `json:"slug"`
		Node string `json:"node"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	if err := control.SetSiteNode(r.Context(), s.root(), req.Slug, req.Node); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	s.syncGuides(r)
	reply(w, nil)
}

// feedbackURL is the website's feedback form with this kiln and Windows
// filled in. The page only asks to open it; it never sends an address.
func (s *Server) feedbackURL(kind string) string {
	q := url.Values{"kiln": {s.Version}}
	if kind == "bug" || kind == "feature" || kind == "feedback" {
		q.Set("type", kind)
	}
	if v := winproc.WindowsVersion(); v != "" {
		q.Set("windows", v)
	}
	return "https://kiln.holostack.in/feedback?" + q.Encode()
}
