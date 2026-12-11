// Package appconf holds per-user app settings in %LOCALAPPDATA%\kiln:
// which stack root the app manages, and app preferences. stack.toml stays
// the source of truth for the stack itself.
package appconf

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Settings struct {
	// Root is the stack folder (holding stack.toml). Empty until first-run setup.
	Root string `json:"root"`
	// StartServers starts the stack whenever the app starts.
	StartServers bool `json:"start_servers"`
	// CheckUpdates checks kiln.holostack.in for a newer release once a day.
	CheckUpdates bool `json:"check_updates"`
	// ResumeServers restarts the stack once after an in-app update stopped it.
	ResumeServers bool `json:"resume_servers,omitempty"`
	// DNSAsked records that the one-time ".test addresses?" question was answered.
	DNSAsked bool `json:"dns_asked,omitempty"`
	// SkipPasswordCheck shows and copies the MySQL password without asking for
	// Windows Hello or the Windows password first. Off (asking) by default.
	SkipPasswordCheck bool `json:"skip_password_check,omitempty"`
	// Widths are the window's column widths in CSS pixels as last dragged, by
	// column (see ui.Columns). A missing column has its default width. Kept here
	// rather than in the page's localStorage, which a new port each launch empties.
	Widths map[string]int `json:"widths,omitempty"`
	// Appearance is the window's look, as chosen in Settings → Appearance.
	Appearance Appearance `json:"appearance,omitzero"`
}

// Appearance holds the window's look. An empty field means the default:
// follow Windows, safety orange, comfortable rows, nothing hidden.
type Appearance struct {
	Theme   string   `json:"theme,omitempty"`   // light or dark; empty follows Windows
	Accent  string   `json:"accent,omitempty"`  // amber, blue, violet, pink or a #rrggbb colour; empty is orange
	Density string   `json:"density,omitempty"` // compact or spacious; empty is comfortable
	Hidden  []string `json:"hidden,omitempty"`  // sections hidden from view (see ui.Hideable)
}

// Dir is %LOCALAPPDATA%\kiln, or KILN_APPDATA when set (tests, previews).
func Dir() (string, error) {
	if d := os.Getenv("KILN_APPDATA"); d != "" {
		return d, nil
	}
	base, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "kiln"), nil
}

func path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "app.json"), nil
}

// Load returns saved settings, or defaults if none are saved yet.
func Load() (Settings, error) {
	s := Settings{StartServers: true, CheckUpdates: true}
	p, err := path()
	if err != nil {
		return s, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

func Save(s Settings) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
