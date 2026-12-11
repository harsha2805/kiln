package sites

import (
	"os"
	"path/filepath"
	"strings"
)

// Htaccess is what a docroot's .htaccess asks of Apache that kiln's nginx
// won't do, since nginx doesn't read .htaccess files. A front controller
// (everything that isn't a file goes to index.php) is left out: kiln's nginx
// does that already.
type Htaccess struct {
	Rules   []string `json:"rules,omitempty"`    // rewrites and redirects
	PHP     []string `json:"php,omitempty"`      // php_value and php_flag lines
	UserINI []string `json:"user_ini,omitempty"` // the same settings as .user.ini lines
	Access  []string `json:"access,omitempty"`   // Deny, Require, Auth*: requests nginx won't block
}

// Empty reports whether nginx would serve the site as Apache does.
func (h Htaccess) Empty() bool { return len(h.Rules)+len(h.PHP)+len(h.Access) == 0 }

// maxLines caps each list: enough to see what the file does.
const maxLines = 12

// ReadHtaccess reads docroot/.htaccess; ok is false when there is none or it
// asks for nothing nginx misses.
func ReadHtaccess(docroot string) (h Htaccess, ok bool) {
	b, err := os.ReadFile(filepath.Join(docroot, ".htaccess"))
	if err != nil || len(b) > 1<<20 {
		return h, false
	}
	h = ParseHtaccess(string(b))
	return h, !h.Empty()
}

// ParseHtaccess sorts the directives in an .htaccess that nginx won't apply.
func ParseHtaccess(text string) Htaccess {
	var h Htaccess
	add := func(list *[]string, line string) {
		if len(*list) < maxLines {
			*list = append(*list, line)
		}
	}
	// Lines inside <IfModule !mod_rewrite.c> are Apache's fallback for
	// servers without rewriting; they don't describe the site.
	var skip []bool
	skipping := func() bool {
		for _, s := range skip {
			if s {
				return true
			}
		}
		return false
	}
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "</") {
			if len(skip) > 0 {
				skip = skip[:len(skip)-1]
			}
			continue
		}
		if strings.HasPrefix(lower, "<") {
			skip = append(skip, strings.HasPrefix(lower, "<ifmodule !"))
			continue
		}
		if skipping() {
			continue
		}
		fields := strings.Fields(line)
		switch strings.ToLower(fields[0]) {
		case "rewriterule":
			if !frontController(fields) {
				add(&h.Rules, line)
			}
		case "redirect", "redirectmatch", "redirectpermanent", "redirecttemp":
			add(&h.Rules, line)
		case "php_value", "php_flag", "php_admin_value", "php_admin_flag":
			add(&h.PHP, line)
			if len(fields) >= 3 && len(h.UserINI) < maxLines {
				v := strings.Join(fields[2:], " ")
				if strings.HasSuffix(strings.ToLower(fields[0]), "_flag") {
					v = map[string]string{"on": "On", "off": "Off", "1": "On", "0": "Off", "true": "On", "false": "Off"}[strings.ToLower(v)]
				}
				if v != "" {
					h.UserINI = append(h.UserINI, fields[1]+" = "+v)
				}
			}
		case "deny", "authtype", "authuserfile", "authname":
			add(&h.Access, line)
		case "require":
			if !strings.EqualFold(strings.Join(fields[1:], " "), "all granted") {
				add(&h.Access, line)
			}
		}
	}
	return h
}

// frontController reports whether a RewriteRule only does what kiln's nginx
// already does: send requests to index.php, pass a header on (target "-"),
// or drop a trailing slash (Laravel's redirect, which its router handles).
func frontController(f []string) bool {
	if len(f) < 3 {
		return true
	}
	target := strings.ToLower(f[2])
	if target == "-" || target == "%1" {
		return true
	}
	target = strings.TrimPrefix(target, "/")
	target, _, _ = strings.Cut(target, "?")
	return target == "index.php" || strings.HasPrefix(target, "index.php/")
}
