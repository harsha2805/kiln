package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/harsha2805/kiln/internal/control"
)

// cmdNew makes a new site in www from a template.
func cmdNew(ctx context.Context, e *env, args []string) error {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	tmpl := fs.String("template", "", "laravel, wordpress, symfony or blank")
	fs.StringVar(tmpl, "t", "", "short for --template")
	php := fs.String("php", "", "PHP version for the site (8.3); the default PHP when left out")
	noDB := fs.Bool("no-db", false, "Laravel: keep SQLite instead of making a MySQL database")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || *tmpl == "" {
		var b strings.Builder
		b.WriteString("needs a name and a template, e.g. kiln new shop --template laravel. Templates:")
		for _, t := range control.Templates {
			fmt.Fprintf(&b, "\n  %-10s %s", t.ID, t.About)
		}
		return usageError{b.String()}
	}
	root, err := e.root()
	if err != nil {
		return err
	}
	start := time.Now()
	var current string
	step := func(label, state string, done, total int64) {
		switch {
		case state == "running" && total > 0:
			if label != current {
				current, start = label, time.Now()
			}
			fmt.Fprintf(e.stdout, "\r  %-34s %s", label, progressText(done, total, time.Since(start)))
		case state == "running" && label != current:
			current = label
			fmt.Fprintf(e.stdout, "  %s ...\n", label)
		case state == "done" && total > 0:
			fmt.Fprintf(e.stdout, "\r  %-34s verified%s\n", label, strings.Repeat(" ", 40))
		}
	}
	c, err := control.CreateSite(ctx, root, control.NewSite{Name: pos[0], Template: *tmpl, PHP: *php, NoDB: *noDB}, step)
	var ne *control.NameError
	if errors.As(err, &ne) && ne.Suggestion != "" {
		return fmt.Errorf("%s (try %s)", ne.Msg, ne.Suggestion)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "\n%s is ready at %s\n", c.Name, c.URL)
	fmt.Fprintf(e.stdout, "  folder:   %s\n  PHP:      %s\n", c.Dir, c.PHP)
	if c.Database != "" {
		fmt.Fprintf(e.stdout, "  database: %s, user %s (the password is in its config)\n", c.Database, c.User)
	}
	if c.Next != "" {
		fmt.Fprintln(e.stdout, "\n"+c.Next)
	}
	return nil
}
