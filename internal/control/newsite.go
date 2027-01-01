package control

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/harsha2805/kiln/internal/config"
	"github.com/harsha2805/kiln/internal/discover"
	"github.com/harsha2805/kiln/internal/model"
	"github.com/harsha2805/kiln/internal/packages"
	"github.com/harsha2805/kiln/internal/render"
	"github.com/harsha2805/kiln/internal/services"
	"github.com/harsha2805/kiln/internal/sites"
	"github.com/harsha2805/kiln/internal/stack"
	"github.com/harsha2805/kiln/internal/winproc"
)

// Template is a kind of site kiln can start from scratch.
type Template struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	About    string `json:"about"`
	DB       bool   `json:"db"`       // gets a MySQL database and a user of its own
	Composer bool   `json:"composer"` // built by Composer, from the internet
}

// Templates are the sites `kiln new` and the app's New site make.
var Templates = []Template{
	{"laravel", "Laravel", "The newest Laravel this PHP runs, installed by Composer, with its MySQL database and tables ready.", true, true},
	{"wordpress", "WordPress", "WordPress with its MySQL database and wp-config.php written. Finish the install in the browser.", true, false},
	{"symfony", "Symfony", "Symfony's skeleton, installed by Composer.", false, true},
	{"blank", "Plain PHP", "An empty site with an index.php to start from.", false, false},
}

// TemplateByID finds a template.
func TemplateByID(id string) (Template, bool) {
	i := slices.IndexFunc(Templates, func(t Template) bool { return t.ID == id })
	if i < 0 {
		return Template{}, false
	}
	return Templates[i], true
}

// NewSite is what to create.
type NewSite struct {
	Name     string `json:"name"`            // the folder in www and the address: shop -> shop.test
	Template string `json:"template"`        // a Templates ID
	PHP      string `json:"php,omitempty"`   // "8.3"; "" = the stack's default
	NoDB     bool   `json:"no_db,omitempty"` // Laravel keeps SQLite instead of a MySQL database
}

// Created is the new site.
type Created struct {
	Name     string `json:"name"`
	Template string `json:"template"`
	URL      string `json:"url"`
	Dir      string `json:"dir"`
	PHP      string `json:"php"`
	Database string `json:"database,omitempty"`
	User     string `json:"user,omitempty"`
	Next     string `json:"next,omitempty"` // what's left to do, in a sentence
	Log      string `json:"log,omitempty"`  // Composer's and artisan's output
}

// StepFunc reports progress: label is the step, state running, done or
// failed; done and total are bytes for downloads, else 0.
type StepFunc func(label, state string, done, total int64)

// sitePlan is a NewSite that passed its checks, ready to build.
type sitePlan struct {
	l                            *stack.Loaded
	t                            Template
	name, key, dir, dbName, user string
	wantDB                       bool
	rootDB                       *sql.DB // open when wantDB; whoever prepared it closes it
}

// CheckNewSite says whether CreateSite would start: the template, the name,
// the PHP version and, for a site with a database, that MySQL answers and
// has no database by that name yet. A *NameError carries a free name to offer.
func CheckNewSite(ctx context.Context, root string, req NewSite) error {
	p, err := prepareSite(ctx, root, req)
	if p != nil && p.rootDB != nil {
		p.rootDB.Close()
	}
	return err
}

func prepareSite(ctx context.Context, root string, req NewSite) (*sitePlan, error) {
	t, ok := TemplateByID(req.Template)
	if !ok {
		return nil, fmt.Errorf("no template %q (there are: %s)", req.Template, strings.Join(templateIDs(), ", "))
	}
	l, err := stack.Load(ctx, root)
	if l == nil || l.Stack == nil {
		if err == nil {
			err = errors.New("the stack couldn't be read")
		}
		return nil, err
	}
	st := l.Stack
	name := strings.TrimSpace(req.Name)
	used := usedNames(l)
	if !config.ValidName(name) {
		return nil, &NameError{Msg: fmt.Sprintf("%q can't be a site name: use lowercase letters, digits and dashes", name), Suggestion: freeName(sites.Slugify(name), used)}
	}
	if _, ok := used[name]; ok {
		return nil, &NameError{Msg: fmt.Sprintf("There's already a site or folder called %s; pick another name", name), Suggestion: freeName(name, used)}
	}
	dir := filepath.Join(l.WWW, name)
	if _, err := os.Lstat(dir); err == nil {
		return nil, &NameError{Msg: fmt.Sprintf("There's already a folder called %s in www; pick another name", name), Suggestion: freeName(name, used)}
	}

	key := req.PHP
	if key == "" {
		if st.DefaultPHP == nil {
			return nil, errors.New("no PHP version is set up yet")
		}
		key = st.DefaultPHP.Key
	}
	build, err := l.Found.Pick(discover.PHP, key)
	if err != nil {
		return nil, err
	}
	key = build.Version.MajorMinor()

	wantDB := t.DB && !req.NoDB
	if t.ID == "wordpress" && req.NoDB {
		return nil, errors.New("WordPress needs a MySQL database")
	}
	dbName, user := strings.ReplaceAll(name, "-", "_"), SiteUserName(name)
	var rootDB *sql.DB
	if wantDB {
		if st.MySQL == nil {
			return nil, errors.New("MySQL is off, and this site needs a database: turn MySQL on (Database page) first" + noDBHint(t))
		}
		if reservedDBUsers[strings.ToLower(user)] || systemSchemas[strings.ToLower(dbName)] {
			return nil, &NameError{Msg: fmt.Sprintf("%s is one of MySQL's own names; pick another name", name), Suggestion: freeName(name+"-site", used)}
		}
		rootDB, err = services.RootDB(ctx, st)
		if err == nil {
			err = rootDB.PingContext(ctx)
		}
		if err != nil {
			if rootDB != nil {
				rootDB.Close()
			}
			return nil, fmt.Errorf("kiln makes the site's database in MySQL, which isn't answering: start the servers first%s (%v)", noDBHint(t), err)
		}
		var n int
		if err := rootDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", dbName).Scan(&n); err != nil {
			rootDB.Close()
			return nil, err
		}
		if n > 0 {
			rootDB.Close()
			return nil, &NameError{Msg: fmt.Sprintf("MySQL already has a database called %s; pick another name so kiln doesn't touch it", dbName), Suggestion: freeName(name+"-2", used)}
		}
	}

	return &sitePlan{l: l, t: t, name: name, key: key, dir: dir, dbName: dbName, user: user, wantDB: wantDB, rootDB: rootDB}, nil
}

// CreateSite makes a new site in www from a template. It builds the site in
// a folder the scanner skips (www\.kiln-new-<name>) and renames it into place
// only once everything worked, so a half-made site is never served; on
// failure that folder and any database it made are removed. Laravel and
// Symfony run Composer with the PHP the site will use, so Composer picks
// versions that PHP can run. A PHP other than the default is pinned in the
// site's .kiln.toml.
func CreateSite(ctx context.Context, root string, req NewSite, step StepFunc) (c Created, err error) {
	if step == nil {
		step = func(string, string, int64, int64) {}
	}
	p, err := prepareSite(ctx, root, req)
	if err != nil {
		return c, err
	}
	if p.rootDB != nil {
		defer p.rootDB.Close()
	}
	l, st, t := p.l, p.l.Stack, p.t
	name, key, dir, dbName, user, wantDB, rootDB := p.name, p.key, p.dir, p.dbName, p.user, p.wantDB, p.rootDB

	stage := filepath.Join(l.WWW, ".kiln-new-"+name)
	if _, err := os.Lstat(stage); err == nil {
		// Left by an attempt that was cut off; it's kiln's own folder.
		if err := os.RemoveAll(stage); err != nil {
			return c, fmt.Errorf("remove %s, left by an earlier attempt: %w", stage, err)
		}
	}
	if err := os.MkdirAll(st.Logs, 0o755); err != nil {
		return c, err
	}
	logPath := filepath.Join(st.Logs, "new-site-"+name+".log")
	logf, err := os.Create(logPath)
	if err != nil {
		return c, err
	}
	defer logf.Close()
	fmt.Fprintf(logf, "kiln: new %s site %s on PHP %s, %s\n\n", t.Title, name, key, time.Now().Format(time.RFC1123))

	var madeDB, madeUser bool
	defer func() {
		if err == nil {
			return
		}
		os.RemoveAll(stage)
		if rootDB != nil && (madeDB || madeUser) {
			dropSiteDB(context.Background(), rootDB, dbName, user, madeDB, madeUser)
		}
	}()

	pool, err := phpFor(l, key, stage)
	if err != nil {
		return c, err
	}
	phpExe := filepath.Join(pool.Build.Dir, "php.exe")
	run := func(label, dir string, args ...string) error {
		step(label, "running", 0, 0)
		if err := runLogged(ctx, logf, logPath, dir, pool, phpExe, args...); err != nil {
			step(label, "failed", 0, 0)
			return fmt.Errorf("%s: %w", label, err)
		}
		step(label, "done", 0, 0)
		return nil
	}

	switch t.ID {
	case "blank":
		if err := os.MkdirAll(stage, 0o755); err != nil {
			return c, err
		}
		if err := os.WriteFile(filepath.Join(stage, "index.php"), []byte(blankIndex(name)), 0o644); err != nil {
			return c, err
		}
	case "wordpress":
		cat, err := packages.Default()
		if err != nil {
			return c, err
		}
		if cat.WordPress == nil {
			return c, errors.New("this kiln has no WordPress to install")
		}
		label := "Download " + cat.WordPress.String()
		step(label, "running", 0, cat.WordPress.Size)
		if err := packages.Unpack(ctx, *cat.WordPress, stage, func(done, total int64) { step(label, "running", done, total) }); err != nil {
			step(label, "failed", 0, 0)
			return c, err
		}
		step(label, "done", cat.WordPress.Size, cat.WordPress.Size)
	case "laravel", "symfony":
		phar, err := composerPhar(ctx, root, step)
		if err != nil {
			return c, err
		}
		pkg := map[string]string{"laravel": "laravel/laravel", "symfony": "symfony/skeleton"}[t.ID]
		if err := run("Install "+t.Title+" with Composer", l.WWW, phar, "create-project", pkg, filepath.Base(stage),
			"--no-interaction", "--prefer-dist", "--no-progress", "--no-ansi"); err != nil {
			return c, err
		}
	}

	site := model.Site{Site: sites.Site{Slug: name}}
	c = Created{Name: name, Template: t.ID, URL: st.URL(site), Dir: dir, PHP: key, Log: logPath}
	if wantDB {
		label := "Create database " + dbName
		step(label, "running", 0, 0)
		madeUser = !userExists(ctx, rootDB, user)
		madeDB = true
		pw := services.RandomPassword(24)
		if err := grantSiteUser(ctx, st, user, dbName, pw); err != nil {
			step(label, "failed", 0, 0)
			return c, err
		}
		step(label, "done", 0, 0)
		c.Database, c.User = dbName, user
		switch t.ID {
		case "laravel":
			env := map[string]string{"DB_CONNECTION": "mysql", "DB_HOST": "127.0.0.1", "DB_PORT": strconv.Itoa(st.MySQL.Port),
				"DB_DATABASE": dbName, "DB_USERNAME": user, "DB_PASSWORD": pw}
			if err := setEnv(filepath.Join(stage, ".env"), env, true); err != nil {
				return c, fmt.Errorf("write .env: %w", err)
			}
		case "wordpress":
			if err := writeWPConfig(stage, dbName, user, pw, st.MySQL.Port); err != nil {
				return c, err
			}
		}
	}
	if t.ID == "laravel" {
		if err := setEnv(filepath.Join(stage, ".env"), map[string]string{"APP_URL": c.URL}, true); err != nil {
			return c, fmt.Errorf("write .env: %w", err)
		}
		if st.Mail != nil {
			mail := map[string]string{"MAIL_MAILER": "smtp", "MAIL_HOST": "127.0.0.1", "MAIL_PORT": strconv.Itoa(st.Mail.SMTPPort)}
			if err := setEnv(filepath.Join(stage, ".env"), mail, true); err != nil {
				return c, fmt.Errorf("write .env: %w", err)
			}
		}
		if wantDB {
			if err := run("Create the tables (artisan migrate)", stage, "artisan", "migrate", "--force", "--no-interaction", "--no-ansi"); err != nil {
				return c, err
			}
		}
	}
	if st.DefaultPHP == nil || key != st.DefaultPHP.Key {
		if err := WriteSiteFile(stage, config.Site{PHP: key}); err != nil {
			return c, err
		}
	}

	label := "Serve it at " + c.URL
	step(label, "running", 0, 0)
	if err := renameRetry(stage, dir); err != nil {
		step(label, "failed", 0, 0)
		return c, fmt.Errorf("move %s into place: %w", name, err)
	}
	if rerr := reloadIfRunning(ctx, root); rerr != nil {
		fmt.Fprintf(logf, "\nkiln: reload: %v\n", rerr) // the watcher serves it within seconds anyway
	}
	step(label, "done", 0, 0)
	switch t.ID {
	case "wordpress":
		c.Next = "Open " + c.URL + " to finish WordPress's install: the site's title and your admin login."
	case "blank":
		c.Next = "Edit index.php in " + dir + "."
	}
	return c, nil
}

func templateIDs() []string {
	var out []string
	for _, t := range Templates {
		out = append(out, t.ID)
	}
	return out
}

func noDBHint(t Template) string {
	if t.ID == "laravel" {
		return ", or make it without a database (it uses SQLite)"
	}
	return ""
}

// usedNames maps every name a site or project has to its folder, and every
// folder in www to itself, so a new site can't take any of them.
func usedNames(l *stack.Loaded) map[string]string {
	used := map[string]string{}
	for _, p := range l.Projects {
		used[p.Name] = p.Dir
	}
	for _, s := range l.Sites {
		used[s.Slug] = s.Dir
	}
	if entries, err := os.ReadDir(l.WWW); err == nil {
		for _, e := range entries {
			n := strings.ToLower(e.Name())
			if _, ok := used[n]; !ok {
				used[n] = filepath.Join(l.WWW, e.Name())
			}
		}
	}
	return used
}

// phpFor is the PHP version key as a site would run it, with its generated
// php.ini on disk so php.exe can load it. A version no site uses yet has no
// pool in the stack, so one is resolved with the new site in the list.
func phpFor(l *stack.Loaded, key, stage string) (*model.PHPPool, error) {
	st := l.Stack
	i := slices.IndexFunc(st.PHP, func(p *model.PHPPool) bool { return p.Key == key })
	if i < 0 {
		list := append(slices.Clone(l.Sites), sites.Site{Name: "kiln-new", Slug: "kiln-new-site", Dir: stage, Docroot: stage, PHP: key})
		var err error
		st, err = model.Resolve(l.Config, l.Found, list, nil)
		if st == nil {
			return nil, err
		}
		if i = slices.IndexFunc(st.PHP, func(p *model.PHPPool) bool { return p.Key == key }); i < 0 {
			return nil, fmt.Errorf("PHP %s isn't installed", key)
		}
	}
	p := st.PHP[i]
	if err := writeUserINI(p); err != nil {
		return nil, err
	}
	files, err := render.Files(st)
	if err != nil {
		return nil, err
	}
	for _, path := range []string{p.INIPath, st.CAFile} {
		if data, ok := files[path]; ok && !exists(path) {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}

// composerPhar is kiln's composer.phar, downloaded and checked the first time.
func composerPhar(ctx context.Context, root string, step StepFunc) (string, error) {
	bin := filepath.Join(root, "bin")
	if p, ok := packages.FindComposer(bin); ok {
		return p, nil
	}
	cat, err := packages.Default()
	if err != nil {
		return "", err
	}
	if cat.Composer == nil {
		return "", errors.New("this kiln has no Composer to install")
	}
	label := "Download " + cat.Composer.String()
	p, err := packages.InstallComposer(ctx, bin, *cat.Composer, func(done, total int64) { step(label, "running", done, total) })
	if err != nil {
		step(label, "failed", 0, 0)
		return "", err
	}
	step(label, "done", cat.Composer.Size, cat.Composer.Size)
	return p, nil
}

// runLogged runs php.exe with args in dir, its output going to logf, with
// the pool's php.ini (PHPRC, so the PHP processes Composer scripts start load
// it too) and no console window. A failure carries the log's last lines.
func runLogged(ctx context.Context, logf *os.File, logPath, dir string, p *model.PHPPool, exe string, args ...string) error {
	fmt.Fprintf(logf, "\n> php %s\n", strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.Env = append(withoutEnv(os.Environ(), "PHPRC", "COMPOSER_NO_INTERACTION", "KILN_PHP"),
		"PHPRC="+filepath.Dir(p.INIPath), "COMPOSER_NO_INTERACTION=1")
	winproc.HideWindow(cmd)
	err := cmd.Run()
	if err == nil {
		return nil
	}
	logf.Sync()
	return fmt.Errorf("%v\n%s\n(everything it printed is in %s)", err, tailLines(logPath, 12), logPath)
}

// withoutEnv drops keys from a Windows environment, where names ignore case.
func withoutEnv(env []string, keys ...string) []string {
	out := env[:0:0]
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if !slices.ContainsFunc(keys, func(x string) bool { return strings.EqualFold(x, k) }) {
			out = append(out, kv)
		}
	}
	return out
}

// tailLines is the last n non-empty lines of a file.
func tailLines(path string, n int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(io.LimitReader(f, 8<<20))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		// Composer follows an error with its whole usage line; skip lines that long.
		if l := strings.TrimRight(sc.Text(), " \r"); l != "" && len(l) < 300 {
			lines = append(lines, l)
			if len(lines) > n {
				lines = lines[1:]
			}
		}
	}
	return strings.Join(lines, "\n")
}

// renameRetry renames, retrying for a few seconds while another program
// (often a virus scanner reading the new files) holds one open.
func renameRetry(from, to string) error {
	var err error
	for i := 0; i < 20; i++ {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return err
}

func userExists(ctx context.Context, db *sql.DB, user string) bool {
	var n int
	db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.user WHERE User = ?", user).Scan(&n)
	return n > 0
}

// dropSiteDB undoes what a failed CreateSite made in MySQL.
func dropSiteDB(ctx context.Context, db *sql.DB, name, user string, dropDB, dropUser bool) {
	if dropDB && dbNameRe.MatchString(name) {
		db.ExecContext(ctx, "DROP DATABASE IF EXISTS `"+name+"`")
	}
	if dropUser && dbNameRe.MatchString(user) {
		for _, host := range []string{"localhost", "127.0.0.1"} {
			db.ExecContext(ctx, "DROP USER IF EXISTS '"+user+"'@'"+host+"'")
		}
	}
}

// writeWPConfig writes wp-config.php from WordPress's own sample: the
// database login, kiln's MySQL address, fresh secret keys and the local
// environment type.
func writeWPConfig(dir, db, user, pw string, port int) error {
	b, err := os.ReadFile(filepath.Join(dir, "wp-config-sample.php"))
	if err != nil {
		return err
	}
	text := string(b)
	for _, r := range [][2]string{
		{"'database_name_here'", "'" + db + "'"},
		{"'username_here'", "'" + user + "'"},
		{"'password_here'", "'" + pw + "'"},
		{"'localhost'", fmt.Sprintf("'127.0.0.1:%d'", port)},
	} {
		if strings.Count(text, r[0]) != 1 {
			return fmt.Errorf("wp-config-sample.php doesn't look as kiln expects (%s)", r[0])
		}
		text = strings.Replace(text, r[0], r[1], 1)
	}
	const phrase = "'put your unique phrase here'"
	if strings.Count(text, phrase) < 8 {
		return errors.New("wp-config-sample.php doesn't look as kiln expects (its secret keys)")
	}
	for strings.Contains(text, phrase) {
		text = strings.Replace(text, phrase, "'"+services.RandomPassword(64)+"'", 1)
	}
	const stop = "/* That's all, stop editing!"
	if i := strings.Index(text, stop); i >= 0 {
		text = text[:i] + "/* Set by kiln: this is a local development copy. */\ndefine( 'WP_ENVIRONMENT_TYPE', 'local' );\n\n" + text[i:]
	}
	return os.WriteFile(filepath.Join(dir, "wp-config.php"), []byte(text), 0o644)
}

func blankIndex(name string) string {
	return `<?php
// ` + name + `: a new site made by kiln. Replace this page with your own.
?><!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>` + name + `</title>
<style>body { font: 16px/1.5 system-ui, sans-serif; margin: 3rem auto; max-width: 36rem; padding: 0 1rem; }</style>
<h1>` + name + `</h1>
<p>This site runs PHP <?= PHP_VERSION ?>. Edit <code><?= htmlspecialchars(__FILE__) ?></code> to make it yours.</p>
</html>
`
}

// WriteSiteFile writes a site's .kiln.toml, or removes it when s sets nothing.
func WriteSiteFile(dir string, s config.Site) error {
	path := filepath.Join(dir, config.SiteFileName)
	if s.PHP == "" && s.Node == "" && s.Docroot == "" && len(s.Aliases) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	var b strings.Builder
	b.WriteString("# kiln settings for this site.\n")
	if err := toml.NewEncoder(&b).Encode(s); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
