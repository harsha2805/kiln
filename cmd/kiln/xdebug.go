package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/harsha2805/kiln/internal/control"
	"github.com/harsha2805/kiln/internal/stack"
)

// cmdXdebug turns Xdebug on or off for one PHP version, or shows it for all.
func cmdXdebug(ctx context.Context, e *env, args []string) error {
	fs := flag.NewFlagSet("xdebug", flag.ContinueOnError)
	php := fs.String("php", "", "PHP version (8.4); the default PHP when left out")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	sub := "status"
	if len(pos) > 0 {
		sub = pos[0]
	}
	if len(pos) > 1 {
		return usageError{"too many arguments"}
	}
	root, err := e.root()
	if err != nil {
		return err
	}
	l, err := stack.Load(ctx, root)
	if l == nil || l.Stack == nil {
		return err
	}
	st := l.Stack
	switch sub {
	case "status":
		tw := tabwriter.NewWriter(e.stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(tw, "PHP\tXDEBUG\tMODE\tSTARTS\tPORT")
		for _, x := range control.XdebugOf(root, st) {
			switch {
			case x.On != nil:
				fmt.Fprintf(tw, "%s\ton\t%s\t%s\t%s\n", x.PHP, x.On.Mode, startText(x.On.Start), x.On.Port)
			case x.Installed:
				fmt.Fprintf(tw, "%s\toff\t\t\t\n", x.PHP)
			case x.Available:
				fmt.Fprintf(tw, "%s\toff (not downloaded)\t\t\t\n", x.PHP)
			default:
				fmt.Fprintf(tw, "%s\tnot available\t\t\t\n", x.PHP)
			}
		}
		tw.Flush()
		fmt.Fprintln(e.stdout, "\nWith starts=trigger, debugging begins when a request asks for it: add ?XDEBUG_TRIGGER=1")
		fmt.Fprintln(e.stdout, "to the address, use the Xdebug browser extension, or set XDEBUG_SESSION=1 for a php command.")
		return nil
	case "on", "off":
	default:
		return usageError{"unknown subcommand " + sub}
	}
	key := *php
	if key == "" {
		if st.DefaultPHP == nil {
			return errors.New("no PHP version is set up yet")
		}
		key = st.DefaultPHP.Key
	}
	on := sub == "on"
	if on && control.XdebugNeedsDownload(ctx, root, key) {
		fmt.Fprintf(e.stdout, "Downloading Xdebug for PHP %s:\n", key)
	}
	if err := control.SetXdebug(ctx, root, key, on, extProgress(e)); err != nil {
		return err
	}
	if !on {
		fmt.Fprintf(e.stdout, "Xdebug is off for PHP %s.\n", key)
		return nil
	}
	fmt.Fprintf(e.stdout, "Xdebug is on for PHP %s. Have your editor listen on port 9003, then add ?XDEBUG_TRIGGER=1\n", key)
	fmt.Fprintln(e.stdout, "to a page's address (or use the Xdebug browser extension) to stop at your breakpoints.")
	fmt.Fprintf(e.stdout, "Settings are in PHP %s's php.ini; `kiln xdebug off --php %s` turns it off again.\n", key, key)
	return nil
}

// startText is xdebug.start_with_request in words.
func startText(s string) string {
	switch strings.ToLower(s) {
	case "trigger":
		return "on trigger"
	case "yes":
		return "every request"
	case "no":
		return "never (xdebug_break)"
	}
	return s
}
