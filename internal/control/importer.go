package control

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/harsha2805/kiln/internal/aiguide"
	"github.com/harsha2805/kiln/internal/model"
	"github.com/harsha2805/kiln/internal/services"
	"github.com/harsha2805/kiln/internal/sites"
	"github.com/harsha2805/kiln/internal/stack"
	"github.com/harsha2805/kiln/internal/winproc"
)

// ImportSource is another local PHP stack (Laragon or XAMPP) found in a
// folder: its projects, and the MySQL databases in its data folder.
type ImportSource struct {
	Kind      string          `json:"kind"` // Laragon or XAMPP
	Dir       string          `json:"dir"`
	WWW       string          `json:"www"`
	MySQL     string          `json:"mysql,omitempty"` // "MySQL 8.4.3", "MariaDB 10.4.32"
	DataDir   string          `json:"data_dir,omitempty"`
	Running   bool            `json:"running"` // its MySQL is running now
	Projects  []ImportProject `json:"projects"`
	Databases []ImportDB      `json:"databases"`
	// KilnMySQL is "" when kiln's MySQL answers, else why databases can't be
	// copied now.
	KilnMySQL string `json:"kiln_mysql,omitempty"`

	bin     string // folder with mysqld.exe, mysqldump.exe, mysql.exe, mysqladmin.exe
	mariadb bool
	version []int
}

// ImportProject is a folder in the other stack's www (htdocs).
type ImportProject struct {
	Name   string `json:"name"`             // the name kiln would serve it under
	Dir    string `json:"dir"`              //
	Served string `json:"served,omitempty"` // kiln already serves this folder, under this name
	DB     string `json:"db,omitempty"`     // the database its .env or wp-config.php names
}

// ImportDB is a database in the other stack's MySQL.
type ImportDB struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	// InKiln: kiln's MySQL has a database of this name already, so it's left alone.
	InKiln bool `json:"in_kiln,omitempty"`
}

// ImportRequest is what to bring over: project folders (as ImportProject.Dir)
// and database names. Env points the projects' .env and wp-config.php at
// kiln's MySQL, each with a user of its own.
type ImportRequest struct {
	Dir       string   `json:"dir"`
	Projects  []string `json:"projects"`
	Databases []string `json:"databases"`
	Env       bool     `json:"env"`
}

// Imported is what Import did.
type Imported struct {
	Kind      string   `json:"kind"`
	Sites     []string `json:"sites"`             // "name" or "name (folder: dir)"
	Databases []string `json:"databases"`         // copied into kiln's MySQL
	Changed   []string `json:"changed,omitempty"` // files Import rewrote
	Notes     []string `json:"notes,omitempty"`
	Log       string   `json:"log,omitempty"`
}

// importSkip are folders a fresh Laragon or XAMPP puts in www (htdocs),
// which aren't anyone's project.
var importSkip = map[string]bool{"dashboard": true, "img": true, "webalizer": true, "xampp": true, "forbidden": true, "restricted": true}

// importSkipDB are databases that come with MySQL, phpMyAdmin or XAMPP.
var importSkipDB = map[string]bool{"mysql": true, "sys": true, "information_schema": true, "performance_schema": true, "phpmyadmin": true, "test": true}

// ImportPlaces are where Laragon and XAMPP install themselves.
var ImportPlaces = []string{`C:\laragon`, `D:\laragon`, `C:\xampp`, `D:\xampp`}

// FindImport looks at dir for Laragon or XAMPP; with dir "" it tries
// ImportPlaces. Nothing is started or changed.
func FindImport(ctx context.Context, root, dir string) (*ImportSource, error) {
	if strings.TrimSpace(dir) == "" {
		for _, d := range ImportPlaces {
			if src, err := FindImport(ctx, root, d); err == nil {
				return src, nil
			}
		}
		return nil, errors.New("no Laragon or XAMPP in " + strings.Join(ImportPlaces, ", ") + "; choose its folder")
	}
	dir, err := filepath.Abs(strings.TrimSpace(dir))
	if err != nil {
		return nil, err
	}
	src := &ImportSource{Dir: dir}
	switch {
	case isDir(filepath.Join(dir, "htdocs")) && isFile(filepath.Join(dir, "mysql", "bin", "mysqld.exe")):
		src.Kind, src.WWW = "XAMPP", filepath.Join(dir, "htdocs")
		src.bin, src.DataDir = filepath.Join(dir, "mysql", "bin"), filepath.Join(dir, "mysql", "data")
	case isDir(filepath.Join(dir, "bin", "mysql")) || isDir(filepath.Join(dir, "www")) && isDir(filepath.Join(dir, "bin")):
		src.Kind, src.WWW = "Laragon", filepath.Join(dir, "www")
		src.bin, src.DataDir = laragonMySQL(dir)
	default:
		return nil, fmt.Errorf("%s isn't a Laragon or XAMPP folder: kiln looks for www and bin\\mysql (Laragon), or htdocs and mysql\\bin (XAMPP)", dir)
	}
	if src.bin != "" && isDir(src.DataDir) {
		out, _ := exec.CommandContext(ctx, filepath.Join(src.bin, "mysqld.exe"), "--version").Output()
		if m := regexp.MustCompile(`Ver (\d+)\.(\d+)\.(\d+)(-MariaDB)?`).FindSubmatch(out); m != nil {
			for _, p := range m[1:4] {
				n, _ := strconv.Atoi(string(p))
				src.version = append(src.version, n)
			}
			src.mariadb = len(m[4]) > 0
			flavor := "MySQL"
			if src.mariadb {
				flavor = "MariaDB"
			}
			src.MySQL = fmt.Sprintf("%s %d.%d.%d", flavor, src.version[0], src.version[1], src.version[2])
		}
	}
	if src.MySQL == "" {
		src.bin, src.DataDir = "", ""
	} else {
		src.Running = winproc.Locked(filepath.Join(src.DataDir, "ibdata1"))
		src.Databases = dataDirSchemas(src.DataDir)
	}

	l, err := stack.Load(ctx, root)
	if l == nil {
		return nil, err
	}
	served := map[string]string{}
	for _, s := range l.Sites {
		served[strings.ToLower(filepath.Clean(s.Dir))] = s.Slug
	}
	for _, p := range l.Projects {
		served[strings.ToLower(filepath.Clean(p.Dir))] = p.Name
	}
	entries, _ := os.ReadDir(src.WWW)
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || importSkip[strings.ToLower(n)] {
			continue
		}
		d := filepath.Join(src.WWW, n)
		p := ImportProject{Name: sites.Slugify(n), Dir: d, Served: served[strings.ToLower(d)], DB: projectDB(d)}
		if p.Served == "" {
			for sd, slug := range served {
				if fi, err := os.Stat(d); err == nil && sameDir(sd, fi) {
					p.Served = slug
				}
			}
		}
		src.Projects = append(src.Projects, p)
	}
	if src.Projects == nil {
		src.Projects = []ImportProject{}
	}
	if src.Databases == nil {
		src.Databases = []ImportDB{}
	}
	if len(src.Databases) > 0 {
		have, err := kilnSchemas(ctx, l.Stack)
		if err != nil {
			src.KilnMySQL = err.Error()
		}
		for i, d := range src.Databases {
			src.Databases[i].InKiln = have[strings.ToLower(d.Name)]
		}
	}
	return src, nil
}

// laragonMySQL finds Laragon's MySQL (or MariaDB) and its data folder: of
// the builds in bin\mysql that have one, the data folder used last.
func laragonMySQL(dir string) (bin, data string) {
	builds, _ := filepath.Glob(filepath.Join(dir, "bin", "mysql", "*", "bin", "mysqld.exe"))
	var newest time.Time
	for _, exe := range builds {
		name := strings.ToLower(filepath.Base(filepath.Dir(filepath.Dir(exe)))) // mysql-8.4.3-winx64
		flavor, rest, ok := strings.Cut(name, "-")
		if !ok {
			continue
		}
		version, _, _ := strings.Cut(rest, "-")
		parts := strings.Split(version, ".")
		// Laragon names data folders mysql-8.4, mysql-8 or mysql.
		for _, cand := range []string{flavor + "-" + strings.Join(parts[:min(2, len(parts))], "."), flavor + "-" + parts[0], flavor} {
			d := filepath.Join(dir, "data", cand)
			fi, err := os.Stat(filepath.Join(d, "ibdata1"))
			if err != nil {
				continue
			}
			if fi.ModTime().After(newest) {
				newest, bin, data = fi.ModTime(), filepath.Dir(exe), d
			}
			break
		}
	}
	return bin, data
}

// dataDirSchemas lists the databases in a MySQL data folder: its folders,
// with MySQL's @XXXX escapes for characters like - decoded.
func dataDirSchemas(dir string) []ImportDB {
	entries, _ := os.ReadDir(dir)
	var dbs []ImportDB
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "#") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		name := decodeSchema(e.Name())
		if importSkipDB[strings.ToLower(name)] {
			continue
		}
		var size int64
		filepath.WalkDir(filepath.Join(dir, e.Name()), func(_ string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if fi, err := d.Info(); err == nil {
					size += fi.Size()
				}
			}
			return nil
		})
		dbs = append(dbs, ImportDB{Name: name, Size: size})
	}
	sort.Slice(dbs, func(i, j int) bool { return dbs[i].Name < dbs[j].Name })
	return dbs
}

var schemaEscape = regexp.MustCompile(`@([0-9a-fA-F]{4})`)

func decodeSchema(s string) string {
	return schemaEscape.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.ParseUint(m[1:], 16, 32)
		return string(rune(n))
	})
}

var wpDBName = regexp.MustCompile(`define\(\s*['"]DB_NAME['"]\s*,\s*['"]([^'"]*)['"]`)

// projectDB is the database a project's .env (or wp-config.php) names.
func projectDB(dir string) string {
	if env, ok := aiguide.EnvDatabase(dir); ok && (env.Conn == "mysql" || env.Conn == "mariadb") {
		return env.Name
	}
	if b, err := os.ReadFile(filepath.Join(dir, "wp-config.php")); err == nil {
		if m := wpDBName.FindSubmatch(b); m != nil {
			return string(m[1])
		}
	}
	return ""
}

// kilnSchemas lists the databases in kiln's MySQL, by lowercase name.
func kilnSchemas(ctx context.Context, st *model.Stack) (map[string]bool, error) {
	if st == nil || st.MySQL == nil {
		return nil, errors.New("kiln's MySQL is off; turn it on to copy databases")
	}
	db, err := services.RootDB(ctx, st)
	if err != nil {
		return nil, errors.New("kiln's MySQL isn't running; start the servers to copy databases")
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var n string
		rows.Scan(&n)
		have[strings.ToLower(n)] = true
	}
	return have, rows.Err()
}

// Import serves the chosen projects where they are and copies the chosen
// databases into kiln's MySQL. The other stack's files stay as they are,
// except for the .env and wp-config.php files Env asks to rewrite. To read
// the databases, its own MySQL is started for a moment, on a named pipe only
// and without its settings file, so it has to be stopped first.
func Import(ctx context.Context, root string, req ImportRequest, step StepFunc) (res Imported, err error) {
	if step == nil {
		step = func(string, string, int64, int64) {}
	}
	src, err := FindImport(ctx, root, req.Dir)
	if err != nil {
		return res, err
	}
	res.Kind = src.Kind
	projects := map[string]ImportProject{}
	for _, p := range src.Projects {
		projects[strings.ToLower(p.Dir)] = p
	}
	var todo []ImportProject
	for _, d := range req.Projects {
		p, ok := projects[strings.ToLower(filepath.Clean(d))]
		if !ok {
			return res, fmt.Errorf("%s isn't a folder in %s", d, src.WWW)
		}
		if p.Served == "" {
			todo = append(todo, p)
		}
	}
	dbs := map[string]ImportDB{}
	for _, d := range src.Databases {
		dbs[strings.ToLower(d.Name)] = d
	}
	var copyDBs []string
	for _, n := range req.Databases {
		d, ok := dbs[strings.ToLower(n)]
		if !ok {
			return res, fmt.Errorf("%s has no database %q", src.Kind, n)
		}
		if d.InKiln {
			res.Notes = append(res.Notes, fmt.Sprintf("%s: kiln's MySQL already has a database of that name, so it was left as it is.", d.Name))
			continue
		}
		copyDBs = append(copyDBs, d.Name)
	}
	if len(copyDBs) > 0 {
		switch {
		case src.KilnMySQL != "":
			return res, errors.New(src.KilnMySQL)
		case src.Running:
			return res, fmt.Errorf("%s's MySQL is running; stop it (%s's Stop all) so kiln can read the databases, then try again", src.Kind, src.Kind)
		}
	}

	l, err := stack.Load(ctx, root)
	if l == nil {
		return res, err
	}
	st := l.Stack

	// Projects first: they need nothing but stack.toml.
	slugOf := map[string]string{} // dir -> name it's served under
	for _, p := range src.Projects {
		if p.Served != "" {
			slugOf[strings.ToLower(p.Dir)] = p.Served
		}
	}
	if len(todo) > 0 {
		label := fmt.Sprintf("Serve %d %s", len(todo), plural(len(todo), "project", "projects"))
		step(label, "running", 0, 0)
		for _, p := range todo {
			added, err := AddProject(ctx, root, p.Dir, "")
			var nameErr *NameError
			if errors.As(err, &nameErr) && nameErr.Suggestion != "" {
				added, err = AddProject(ctx, root, p.Dir, nameErr.Suggestion)
			}
			if err != nil {
				step(label, "failed", 0, 0)
				return res, fmt.Errorf("serve %s: %w", p.Dir, err)
			}
			slugOf[strings.ToLower(p.Dir)] = added.Name
			s := added.Name
			if added.Name != p.Name {
				s += " (" + filepath.Base(p.Dir) + ")"
			}
			res.Sites = append(res.Sites, s)
			for _, w := range added.Warnings {
				res.Notes = append(res.Notes, added.Name+": "+w)
			}
		}
		step(label, "done", 0, 0)
	}

	if len(copyDBs) > 0 {
		if err := os.MkdirAll(st.Logs, 0o755); err != nil {
			return res, err
		}
		res.Log = filepath.Join(st.Logs, "import.log")
		logf, err := os.Create(res.Log)
		if err != nil {
			return res, err
		}
		defer logf.Close()
		fmt.Fprintf(logf, "kiln: import from %s at %s (%s), %s\n", src.Kind, src.Dir, src.MySQL, time.Now().Format(time.RFC1123))

		label := "Start " + src.Kind + "'s " + src.MySQL
		step(label, "running", 0, 0)
		srv, err := startTheirMySQL(ctx, src, st, logf)
		if err != nil {
			step(label, "failed", 0, 0)
			return res, err
		}
		step(label, "done", 0, 0)
		stopped := false
		stop := func() {
			if !stopped {
				stopped = true
				label := "Stop " + src.Kind + "'s " + strings.Fields(src.MySQL)[0]
				step(label, "running", 0, 0)
				srv.stop()
				step(label, "done", 0, 0)
			}
		}
		defer stop()
		for _, name := range copyDBs {
			label := "Copy database " + name
			step(label, "running", 0, 0)
			err := srv.copyDB(ctx, st, name, logf, func(n int64) { step(label, "running", n, 0) })
			if err != nil {
				step(label, "failed", 0, 0)
				logf.Sync()
				return res, fmt.Errorf("copy %s: %w\n%s\n(the whole log is %s)", name, err, tailLines(res.Log, 8), res.Log)
			}
			step(label, "done", 0, 0)
			res.Databases = append(res.Databases, name)
		}
		stop()
	}

	if req.Env {
		have, err := kilnSchemas(ctx, st)
		if err != nil {
			res.Notes = append(res.Notes, "The .env files weren't changed: "+err.Error())
		} else {
			label := "Point the sites at kiln's MySQL"
			step(label, "running", 0, 0)
			for _, d := range req.Projects {
				slug := slugOf[strings.ToLower(filepath.Clean(d))]
				if slug == "" {
					continue
				}
				changed, note := pointAtKiln(ctx, st, slug, filepath.Clean(d), have)
				res.Changed = append(res.Changed, changed...)
				if note != "" {
					res.Notes = append(res.Notes, note)
				}
			}
			step(label, "done", 0, 0)
		}
	}
	if src.Kind == "Laragon" && len(todo) > 0 {
		res.Notes = append(res.Notes, "Laragon's lines in the Windows hosts file are left as they are; kiln's addresses don't need them.")
	}
	return res, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// pointAtKiln gives a served project a MySQL user of its own on its
// database, and writes that login and kiln's address into its .env (or
// wp-config.php). It returns the files it changed, or a note on why it
// changed nothing.
func pointAtKiln(ctx context.Context, st *model.Stack, slug, dir string, have map[string]bool) ([]string, string) {
	db := projectDB(dir)
	switch {
	case db == "":
		return nil, ""
	case !localDBHost(dir):
		return nil, fmt.Sprintf("%s: its database is on another machine, so its settings weren't changed.", slug)
	case !have[strings.ToLower(db)]:
		return nil, fmt.Sprintf("%s: its database %s isn't in kiln's MySQL, so its settings weren't changed.", slug, db)
	case !dbNameRe.MatchString(db):
		return nil, fmt.Sprintf("%s: kiln makes users only for database names of letters, digits, _ and $ (not %q); its settings weren't changed.", slug, db)
	}
	user := SiteUserName(slug)
	if reservedDBUsers[strings.ToLower(user)] || systemSchemas[strings.ToLower(db)] {
		return nil, fmt.Sprintf("%s: its settings weren't changed (%s is one of MySQL's own).", slug, user)
	}
	pw := services.RandomPassword(24)
	if err := grantSiteUser(ctx, st, user, db, pw); err != nil {
		return nil, fmt.Sprintf("%s: making its MySQL user failed: %v", slug, err)
	}
	port := strconv.Itoa(st.MySQL.Port)
	if env := filepath.Join(dir, ".env"); isFile(env) {
		if err := SetEnv(env, map[string]string{"DB_HOST": "127.0.0.1", "DB_PORT": port, "DB_USERNAME": user, "DB_PASSWORD": pw}); err != nil {
			return nil, fmt.Sprintf("%s: user %s is ready, but writing .env failed: %v", slug, user, err)
		}
		note := ""
		if isFile(filepath.Join(dir, "bootstrap", "cache", "config.php")) {
			note = slug + ": its configuration is cached; run php artisan config:clear in its folder so Laravel reads the new .env."
		}
		return []string{env}, note
	}
	wp := filepath.Join(dir, "wp-config.php")
	if err := setWPLogin(wp, user, pw, "127.0.0.1:"+port); err != nil {
		return nil, fmt.Sprintf("%s: user %s is ready, but writing wp-config.php failed: %v", slug, user, err)
	}
	return []string{wp}, ""
}

var wpDBHost = regexp.MustCompile(`define\(\s*['"]DB_HOST['"]\s*,\s*['"]([^'"]*)['"]`)

// localDBHost reports whether a project's .env (or wp-config.php) has its
// database on this machine: no host, localhost or a loopback address.
func localDBHost(dir string) bool {
	host := ""
	if env, ok := aiguide.EnvDatabase(dir); ok {
		host = env.Host
	} else if b, err := os.ReadFile(filepath.Join(dir, "wp-config.php")); err == nil {
		if m := wpDBHost.FindSubmatch(b); m != nil {
			host = string(m[1])
		}
	}
	if h, _, ok := strings.Cut(host, ":"); ok && !strings.Contains(h, "[") {
		host = h // WordPress's host:port
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	return host == "" || host == "localhost" || host == "::1" || strings.HasPrefix(host, "127.")
}

// setWPLogin replaces the DB_USER, DB_PASSWORD and DB_HOST values in a
// wp-config.php, keeping everything else.
func setWPLogin(path, user, pw, host string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(b)
	for key, v := range map[string]string{"DB_USER": user, "DB_PASSWORD": pw, "DB_HOST": host} {
		re := regexp.MustCompile(`(define\(\s*['"]` + key + `['"]\s*,\s*)(?:'[^']*'|"[^"]*")`)
		if !re.MatchString(text) {
			return fmt.Errorf("no define('%s', ...) to change", key)
		}
		quoted := "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
		text = re.ReplaceAllStringFunc(text, func(m string) string { return re.FindStringSubmatch(m)[1] + quoted })
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// theirMySQL is the other stack's mysqld, started by Import.
type theirMySQL struct {
	src  *ImportSource
	pipe string
	cmd  *exec.Cmd
	job  *winproc.Job
	done chan error
	log  io.Writer
}

func (src *ImportSource) atLeast(major, minor int) bool {
	return len(src.version) >= 2 && (src.version[0] > major || src.version[0] == major && src.version[1] >= minor)
}

// startTheirMySQL starts the other stack's mysqld on its own data folder:
// without its my.ini (which names its ports and paths), with no TCP port, no
// login checks and a named pipe only this machine can open, and waits until
// it answers.
func startTheirMySQL(ctx context.Context, src *ImportSource, st *model.Stack, logf io.Writer) (*theirMySQL, error) {
	if winproc.Locked(filepath.Join(src.DataDir, "ibdata1")) {
		return nil, fmt.Errorf("%s's MySQL is running; stop it so kiln can read the databases", src.Kind)
	}
	tmp := filepath.Join(st.Data, "kiln", "import")
	os.MkdirAll(tmp, 0o755)
	// Logins a run that was cut off left behind.
	if old, _ := filepath.Glob(filepath.Join(tmp, "client-*.cnf")); len(old) > 0 {
		for _, f := range old {
			os.Remove(f)
		}
	}
	pipe := fmt.Sprintf("kiln-import-%d", os.Getpid())
	args := []string{"--no-defaults",
		"--basedir=" + filepath.Dir(src.bin),
		"--datadir=" + src.DataDir,
		"--skip-grant-tables", "--skip-networking",
		"--enable-named-pipe", "--socket=" + pipe,
		"--log-error=" + filepath.Join(tmp, "mysqld.log"),
		"--pid-file=" + filepath.Join(tmp, "mysqld.pid"),
	}
	if !src.mariadb && src.atLeast(8, 0) {
		args = append(args, "--mysqlx=OFF", "--skip-log-bin")
	}
	fmt.Fprintf(logf, "\n> %s %s\n", filepath.Join(src.bin, "mysqld.exe"), strings.Join(args, " "))
	os.Remove(filepath.Join(tmp, "mysqld.log"))
	cmd := exec.Command(filepath.Join(src.bin, "mysqld.exe"), args...)
	cmd.Stdout, cmd.Stderr = logf, logf
	winproc.HideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", src.MySQL, err)
	}
	m := &theirMySQL{src: src, pipe: pipe, cmd: cmd, done: make(chan error, 1), log: logf}
	// If kiln dies while it runs, Windows ends it with the job.
	if job, err := winproc.NewJob(); err == nil {
		job.Assign(cmd.Process.Pid)
		m.job = job
	}
	go func() { m.done <- cmd.Wait() }()
	deadline := time.Now().Add(3 * time.Minute) // a crash recovery can take a while
	for time.Now().Before(deadline) {
		select {
		case err := <-m.done:
			m.done <- err
			m.closeJob()
			return nil, fmt.Errorf("%s stopped while starting (%v):\n%s", src.MySQL, err, tailLines(filepath.Join(tmp, "mysqld.log"), 8))
		case <-ctx.Done():
			m.stop()
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
		if m.admin(ctx, "ping") == nil {
			return m, nil
		}
	}
	m.stop()
	return nil, fmt.Errorf("%s didn't answer within 3 minutes:\n%s", src.MySQL, tailLines(filepath.Join(tmp, "mysqld.log"), 8))
}

func (m *theirMySQL) conn() []string {
	return []string{"--protocol=PIPE", "--socket=" + m.pipe, "--user=root"}
}

func (m *theirMySQL) admin(ctx context.Context, verb string) error {
	cmd := exec.CommandContext(ctx, filepath.Join(m.src.bin, "mysqladmin.exe"), append(m.conn(), "--connect-timeout=2", verb)...)
	winproc.HideWindow(cmd)
	return cmd.Run()
}

// stop shuts it down cleanly, so its own stack starts it next time without a
// crash recovery; one that won't stop is ended.
func (m *theirMySQL) stop() {
	select {
	case err := <-m.done:
		m.done <- err
	default:
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		m.admin(ctx, "shutdown")
		cancel()
		select {
		case <-m.done:
		case <-time.After(2 * time.Minute):
			m.cmd.Process.Kill()
			<-m.done
		}
	}
	m.closeJob()
}

func (m *theirMySQL) closeJob() {
	if m.job != nil {
		m.job.Close()
		m.job = nil
	}
}

// copyDB streams mysqldump from their server into kiln's mysql client. A
// failed copy drops what it made: kiln had no database of that name before.
func (m *theirMySQL) copyDB(ctx context.Context, st *model.Stack, name string, logf io.Writer, progress func(int64)) error {
	sec, err := services.LoadSecrets(st)
	if err != nil {
		return err
	}
	pw := ""
	if sec.MySQLRootApplied {
		pw = sec.MySQLRootPassword
	}
	cnf, err := os.CreateTemp(filepath.Join(st.Data, "kiln", "import"), "client-*.cnf")
	if err != nil {
		return err
	}
	fmt.Fprintf(cnf, "[client]\nuser=root\npassword=\"%s\"\nhost=127.0.0.1\nport=%d\n", pw, st.MySQL.Port)
	cnf.Close()
	defer os.Remove(cnf.Name())

	dumpArgs := append(m.conn(), "--single-transaction", "--routines", "--triggers", "--events", "--hex-blob",
		"--default-character-set=utf8mb4", "--no-tablespaces", "--databases", name)
	if !m.src.mariadb && m.src.atLeast(5, 6) {
		dumpArgs = append(dumpArgs, "--set-gtid-purged=OFF")
	}
	dump := exec.CommandContext(ctx, filepath.Join(m.src.bin, "mysqldump.exe"), dumpArgs...)
	load := exec.CommandContext(ctx, filepath.Join(st.MySQL.Build.Dir, "bin", "mysql.exe"),
		"--defaults-extra-file="+cnf.Name(), "--protocol=TCP", "--default-character-set=utf8mb4", "--max-allowed-packet=1G")
	winproc.HideWindow(dump)
	winproc.HideWindow(load)
	var dumpErr, loadErr bytes.Buffer
	dump.Stderr = io.MultiWriter(logf, &dumpErr)
	load.Stderr = io.MultiWriter(logf, &loadErr)
	out, err := dump.StdoutPipe()
	if err != nil {
		return err
	}
	in, err := load.StdinPipe()
	if err != nil {
		return err
	}
	fmt.Fprintf(logf, "\n> mysqldump %s | mysql\n", name)
	if err := load.Start(); err != nil {
		return err
	}
	if err := dump.Start(); err != nil {
		in.Close()
		load.Wait()
		return err
	}
	copyErr := filterDump(out, in, m.src.mariadb, progress)
	in.Close()
	if copyErr != nil {
		// kiln's client stopped reading; mysqldump would wait on the pipe forever.
		dump.Process.Kill()
	}
	dErr, lErr := dump.Wait(), load.Wait()
	// When kiln's client fails, mysqldump is ended above: its error says nothing.
	switch {
	case lErr != nil:
		err = fmt.Errorf("loading into kiln's MySQL: %v %s", lErr, strings.TrimSpace(loadErr.String()))
	case dErr != nil:
		err = fmt.Errorf("mysqldump: %v %s", dErr, strings.TrimSpace(dumpErr.String()))
	case copyErr != nil:
		err = copyErr
	}
	if err != nil {
		if db, e := services.RootDB(context.Background(), st); e == nil && dbNameRe.MatchString(name) {
			db.Exec("DROP DATABASE IF EXISTS `" + name + "`")
			db.Close()
		}
	}
	return err
}

// mariaCollations are MariaDB 11's default collations, which MySQL doesn't
// have, and MySQL's nearest.
var mariaCollations = strings.NewReplacer(
	"utf8mb4_uca1400_ai_ci", "utf8mb4_0900_ai_ci",
	"utf8mb4_uca1400_as_cs", "utf8mb4_0900_as_cs",
	"utf8mb4_uca1400_as_ci", "utf8mb4_0900_as_ci",
)

// noAutoCreateUser is the sql_mode MySQL 5.7 and MariaDB dumps set before
// each routine and trigger; MySQL 8 refuses it.
// definer is the account a view, trigger, routine or event runs as. That
// account rarely exists in kiln's MySQL, which would make the object fail when
// used, so it becomes kiln's root (CURRENT_USER, the account loading the dump).
// MariaDB writes a role, or an account it has no name for, without @host.
var definer = regexp.MustCompile("DEFINER=(`[^`]*`|'[^']*'|[\\w.$-]+)(@(`[^`]*`|'[^']*'|[\\w.%$-]+))?")

var noAutoCreateUser = regexp.MustCompile(`,NO_AUTO_CREATE_USER|NO_AUTO_CREATE_USER,?`)

// filterDump copies a dump line by line. Outside the data rows it makes
// kiln's root the definer of views, triggers, routines and events, and drops
// NO_AUTO_CREATE_USER from sql_mode lines; from MariaDB it also drops the
// sandbox line its mysqldump starts with (MySQL's client refuses it) and maps
// its newer collations to MySQL's.
func filterDump(r io.Reader, w io.Writer, mariadb bool, progress func(int64)) error {
	br := bufio.NewReaderSize(r, 1<<20)
	bw := bufio.NewWriterSize(w, 1<<20)
	var n int64
	last := time.Now()
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			n += int64(len(line))
			switch {
			case mariadb && bytes.HasPrefix(line, []byte("/*M!999999\\- enable the sandbox mode */")):
				line = nil
			case bytes.HasPrefix(line, []byte("INSERT INTO ")):
			default:
				if bytes.Contains(line, []byte("DEFINER=")) {
					line = definer.ReplaceAll(line, []byte("DEFINER=CURRENT_USER"))
				}
				if bytes.Contains(line, []byte("NO_AUTO_CREATE_USER")) {
					line = noAutoCreateUser.ReplaceAll(line, nil)
				}
				if mariadb {
					line = []byte(mariaCollations.Replace(string(line)))
				}
			}
			if _, werr := bw.Write(line); werr != nil {
				return werr
			}
			if time.Since(last) > 300*time.Millisecond {
				progress(n)
				last = time.Now()
			}
		}
		if err == io.EOF {
			progress(n)
			return bw.Flush()
		}
		if err != nil {
			return err
		}
	}
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func sameDir(p string, fi os.FileInfo) bool {
	o, err := os.Stat(p)
	return err == nil && os.SameFile(o, fi)
}
