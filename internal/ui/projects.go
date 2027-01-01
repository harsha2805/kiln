package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"

	"github.com/harsha2805/kiln/internal/control"
	"github.com/harsha2805/kiln/internal/packages"
	"github.com/harsha2805/kiln/internal/sites"
	"github.com/harsha2805/kiln/internal/winproc"
)

// projectView is a folder listed in stack.toml's [projects] that isn't being
// served, so the Sites tab can say why and offer to take it off the list.
type projectView struct {
	Name    string `json:"name"`
	Dir     string `json:"dir"`
	Missing bool   `json:"missing"` // the folder is gone (moved, or on a drive that's unplugged)
}

// handlePickFolder shows the Windows folder picker. An empty dir means the
// user cancelled.
func (s *Server) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	json.NewDecoder(r.Body).Decode(&req) // an empty body asks for a project folder
	if req.Title == "" {
		req.Title = "Choose a project folder to serve"
	}
	dir, err := winproc.PickFolder(req.Title)
	if err != nil {
		replyErr(w, http.StatusInternalServerError, err)
		return
	}
	reply(w, map[string]string{"dir": dir})
}

func (s *Server) handleProjectAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir  string `json:"dir"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	root := s.root()
	if root == "" {
		replyErr(w, http.StatusConflict, errors.New("kiln is not set up yet"))
		return
	}
	res, err := control.AddProject(r.Context(), root, req.Dir, req.Name)
	var nameErr *control.NameError
	if errors.As(err, &nameErr) {
		// The only case that needs the user: the dashboard asks for another name.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": nameErr.Msg, "suggestion": nameErr.Suggestion})
		return
	}
	if err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	reply(w, res)
}

// handleSiteTemplates lists what New site can make.
func (s *Server) handleSiteTemplates(w http.ResponseWriter, r *http.Request) {
	v := struct {
		Templates []control.Template `json:"templates"`
		WordPress string             `json:"wordpress,omitempty"`
	}{Templates: control.Templates}
	if cat, err := packages.Default(); err == nil && cat.WordPress != nil {
		v.WordPress = cat.WordPress.Version
	}
	reply(w, v)
}

// handleSiteNew makes a site from a template as a job. The checks run first,
// so a name that can't be used comes back at once (409 with a free name to
// offer) rather than as a failed job.
func (s *Server) handleSiteNew(w http.ResponseWriter, r *http.Request) {
	var req control.NewSite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	root := s.root()
	if root == "" {
		replyErr(w, http.StatusConflict, errors.New("kiln is not set up yet"))
		return
	}
	err := control.CheckNewSite(r.Context(), root, req)
	var nameErr *control.NameError
	if errors.As(err, &nameErr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": nameErr.Msg, "suggestion": nameErr.Suggestion})
		return
	}
	if err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	s.startJob(w, "Creating "+req.Name, func(ctx context.Context, j *Job) error {
		c, err := control.CreateSite(ctx, root, req, func(label, state string, done, total int64) { s.step(j, label, state, done, total) })
		if err != nil {
			return err
		}
		s.mu.Lock()
		j.Result = c
		s.mu.Unlock()
		return nil
	})
}

// handleImportFind looks for Laragon, XAMPP or WampServer in a folder (where they
// usually live when dir is ""), and lists what it has. Nothing changes.
func (s *Server) handleImportFind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir string `json:"dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	root := s.root()
	if root == "" {
		replyErr(w, http.StatusConflict, errors.New("kiln is not set up yet"))
		return
	}
	src, err := control.FindImport(r.Context(), root, req.Dir)
	if err != nil {
		replyErr(w, http.StatusNotFound, err)
		return
	}
	reply(w, src)
}

// handleImport serves the chosen projects and copies the chosen databases,
// as a job whose result says what changed.
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	var req control.ImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	root := s.root()
	if root == "" {
		replyErr(w, http.StatusConflict, errors.New("kiln is not set up yet"))
		return
	}
	src, err := control.FindImport(r.Context(), root, req.Dir)
	if err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	req.Dir = src.Dir
	s.startJob(w, "Importing from "+src.Kind, func(ctx context.Context, j *Job) error {
		res, err := control.Import(ctx, root, req, func(label, state string, done, total int64) { s.step(j, label, state, done, total) })
		if err != nil {
			return err
		}
		s.mu.Lock()
		j.Result = res
		s.mu.Unlock()
		return nil
	})
}

func (s *Server) handleProjectRemove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	root := s.root()
	if root == "" {
		replyErr(w, http.StatusConflict, errors.New("kiln is not set up yet"))
		return
	}
	if err := control.RemoveProject(r.Context(), root, req.Name); err != nil {
		replyErr(w, http.StatusBadRequest, err)
		return
	}
	reply(w, nil)
}

// unserved lists the projects in [projects] that no site came from.
func unserved(projects []sites.Project, served []siteView) []projectView {
	out := []projectView{}
	for _, p := range projects {
		found := false
		for _, s := range served {
			found = found || (s.Project && s.Slug == p.Name)
		}
		if !found {
			st, err := os.Stat(p.Dir)
			out = append(out, projectView{Name: p.Name, Dir: p.Dir, Missing: err != nil || !st.IsDir()})
		}
	}
	return out
}
