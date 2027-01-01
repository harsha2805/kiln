package main

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/harsha2805/kiln/internal/control"
)

// cmdImport brings Laragon's, XAMPP's or WampServer's projects and databases over.
func cmdImport(ctx context.Context, e *env, args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	noDB := fs.Bool("no-db", false, "serve the projects only; leave the databases")
	noSites := fs.Bool("no-sites", false, "copy the databases only")
	envFlag := fs.Bool("env", false, "point each project's .env or wp-config.php at kiln's MySQL, with a user of its own")
	dry := fs.Bool("dry-run", false, "show what's there and change nothing")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usageError{"takes one folder, e.g. kiln import C:\\laragon"}
	}
	root, err := e.root()
	if err != nil {
		return err
	}
	dir := ""
	if len(pos) == 1 {
		dir = pos[0]
	}
	src, err := control.FindImport(ctx, root, dir)
	if err != nil {
		return err
	}
	req := control.ImportRequest{Dir: src.Dir, Env: *envFlag, Projects: []string{}, Databases: []string{}}
	fmt.Fprintf(e.stdout, "%s at %s\n", src.Kind, src.Dir)
	fmt.Fprintf(e.stdout, "\nProjects in %s:\n", src.WWW)
	if len(src.Projects) == 0 {
		fmt.Fprintln(e.stdout, "  (none)")
	}
	for _, p := range src.Projects {
		note := ""
		switch {
		case *noSites:
			note = "skipped (--no-sites)"
		case p.Served != "":
			note = "already served as " + p.Served
			req.Projects = append(req.Projects, p.Dir) // for --env
		default:
			req.Projects = append(req.Projects, p.Dir)
		}
		if p.DB != "" {
			note = strings.TrimPrefix(note+", database "+p.DB, ", ")
		}
		fmt.Fprintf(e.stdout, "  %-24s %s\n", p.Name, note)
	}
	if len(src.Servers) == 0 {
		fmt.Fprintln(e.stdout, "\nNo MySQL with a data folder found.")
	}
	for _, srv := range src.Servers {
		fmt.Fprintf(e.stdout, "\nDatabases in %s (%s):\n", srv.Name, srv.DataDir)
		if !slices.ContainsFunc(src.Databases, func(d control.ImportDB) bool { return d.Server == srv.Name }) {
			fmt.Fprintln(e.stdout, "  (none)")
		}
		for _, d := range src.Databases {
			if d.Server != srv.Name {
				continue
			}
			note := fmt.Sprintf("%.1f MB", float64(d.Size)/(1<<20))
			switch {
			case d.InKiln:
				note += ", kiln's MySQL already has one; left alone"
			case *noDB:
				note += ", skipped (--no-db)"
			case d.ID != d.Name:
				note += ", skipped: " + src.Servers[0].Name + " has one of this name too; kiln's window can take this one instead"
			default:
				req.Databases = append(req.Databases, d.ID)
			}
			fmt.Fprintf(e.stdout, "  %-24s %s\n", d.Name, note)
		}
	}
	if *dry {
		fmt.Fprintln(e.stdout, "\n--dry-run: nothing changed.")
		return nil
	}
	if len(req.Databases) == 0 && !*envFlag && !slices.ContainsFunc(src.Projects, func(p control.ImportProject) bool { return p.Served == "" && slices.Contains(req.Projects, p.Dir) }) {
		fmt.Fprintln(e.stdout, "\nNothing to import.")
		return nil
	}
	fmt.Fprintln(e.stdout)
	res, err := control.Import(ctx, root, req, func(label, state string, done, total int64) {
		switch state {
		case "running":
			if strings.HasPrefix(label, "Copy database") {
				fmt.Fprintf(e.stdout, "\r  %-34s %.1f MB", label, float64(done)/(1<<20))
			} else {
				fmt.Fprintf(e.stdout, "  %s ...\n", label)
			}
		case "done", "failed":
			if strings.HasPrefix(label, "Copy database") {
				if state == "failed" {
					fmt.Fprintln(e.stdout)
					return
				}
				fmt.Fprintf(e.stdout, "\r  %-34s done%s\n", label, strings.Repeat(" ", 20))
			}
		}
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout)
	if len(res.Sites) > 0 {
		fmt.Fprintf(e.stdout, "Serving: %s\n", strings.Join(res.Sites, ", "))
	}
	if len(res.Databases) > 0 {
		fmt.Fprintf(e.stdout, "Copied into kiln's MySQL: %s\n", strings.Join(res.Databases, ", "))
	}
	for _, f := range res.Changed {
		fmt.Fprintf(e.stdout, "Changed: %s\n", f)
	}
	for _, n := range res.Notes {
		fmt.Fprintln(e.stdout, "Note: "+n)
	}
	if len(res.Databases) > 0 && !*envFlag && !*noSites {
		fmt.Fprintln(e.stdout, "\nThe projects' .env files still name the old login and port; run kiln import again with --env, or set DB_PORT and a login yourself.")
	}
	return nil
}
