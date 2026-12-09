# kiln

> kiln is a free, open-source (Apache 2.0) local web development environment for Windows 10 and 11. It runs nginx, PHP and MySQL: every folder in `www` is served at `name.test` within seconds, each site on its own PHP version (8.1 to 8.5 side by side), over HTTPS trusted by Windows. `php` and `composer` in a terminal follow the site you're in. Made by Harsha (HoloStack).

Key facts:

@if ($release)
- Current version: {{ $release['version'] }} ([changelog]({{ \App\Support\Seo::url('/changelog') }}), [download]({{ \App\Support\Seo::url('/download') }})).
@endif
- Free for any use, including commercial and client work. No paid tier, no account, no telemetry.
- Installs for the current Windows account without an administrator prompt. Turning on `.test` addresses and HTTPS each asks Windows once, and putting kiln's `php` first on PATH asks for admin once if another PHP is on the system PATH.
- Servers download from their publishers (nginx.org, windows.php.net, cdn.mysql.com) and are checked against pinned SHA-256 hashes. Signed updates.
- Includes phpMyAdmin, Mailpit (catches outgoing mail), SQL Server drivers for PHP, a `kiln` command line, and a per-site "AI guide" that writes `AGENTS.md` / `CLAUDE.md` pointers for coding agents (Claude Code, Codex, Cursor, Copilot).
- Appearance: light, dark or follow Windows, accent colours, compact rows, and hideable pages and columns.
- Runs alongside Laragon, XAMPP and WampServer; picks free ports if 80 and 3306 are taken.
- Limits: Windows only; nginx only (no Apache, `.htaccess` is not read); MySQL is the only database server; not code-signed yet.

## Questions

@foreach (\App\Support\Seo::homeFaq() as $item)
- **{{ $item['q'] }}** {{ $item['a'] }}
@endforeach

## Pages

- [Home]({{ \App\Support\Seo::url('/') }}): features and download
- [Changelog]({{ \App\Support\Seo::url('/changelog') }}): what changed in each version
- [Privacy]({{ \App\Support\Seo::url('/privacy') }}): what kiln sends over the network
- [Source code]({{ \App\Http\Controllers\SiteController::REPO }})
- [All guides in one file]({{ \App\Support\Seo::url('/llms-full.txt') }})

## Guides

@foreach ($posts as $post)
- [{{ $post['title'] }}]({{ \App\Support\Seo::url('/blog/'.$post['slug'].'.md') }}): {{ $post['description'] }}
@endforeach
