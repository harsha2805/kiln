package control

import (
	"context"
	"fmt"

	"github.com/harsha2805/kiln/internal/config"
	"github.com/harsha2805/kiln/internal/render"
	"github.com/harsha2805/kiln/internal/shim"
	"github.com/harsha2805/kiln/internal/stack"
)

// RefreshNode tells terminals about a change to the Node.js versions or to
// which one a site runs. No server uses Node, so nothing restarts.
func RefreshNode(ctx context.Context, root string) error {
	l, err := stack.Load(ctx, root)
	if l == nil || l.Stack == nil {
		return err
	}
	if err := shim.Write(root, render.ShimMap(l.Stack)); err != nil {
		return err
	}
	if err := shim.SyncNode(shim.Dir(), len(l.Stack.Node) > 0); err != nil {
		return fmt.Errorf("updating the node, npm and npx commands: %w", err)
	}
	return nil
}

// SetDefaultNode makes version ("22", "22.24.0"; "" for the newest installed)
// the Node.js for sites that don't ask for one.
func SetDefaultNode(ctx context.Context, root, version string) error {
	if version != "" && !config.ValidVersion(version) {
		return fmt.Errorf("%q is not a version like 22", version)
	}
	if err := config.SetKey(root, "node", "default", fmt.Sprintf("%q", version)); err != nil {
		return err
	}
	return RefreshNode(ctx, root)
}

// SetSiteNode pins a site to a Node.js version in its .kiln.toml; "" goes back
// to its .nvmrc, package.json or the default.
func SetSiteNode(ctx context.Context, root, slug, version string) error {
	if version != "" && !config.ValidVersion(version) {
		return fmt.Errorf("%q is not a version like 22", version)
	}
	l, err := stack.Load(ctx, root)
	if err != nil {
		return err
	}
	for _, s := range l.Stack.Sites {
		if s.Slug != slug {
			continue
		}
		over, _, err := config.LoadSite(s.Dir)
		if err != nil {
			return err
		}
		over.Node = version
		if err := WriteSiteFile(s.Dir, over); err != nil {
			return err
		}
		return RefreshNode(ctx, root)
	}
	return fmt.Errorf("no site %q", slug)
}
