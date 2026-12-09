# Feature ideas from comparing kiln with Laragon, XAMPP, WampServer, Herd and DDEV

Collected 2026-12-08 while writing the comparison posts (see [SEO.md](SEO.md)). Each idea names who has it today,
what it would win, and a rough size. None is started. The clean-room rule ([SPEC.md](SPEC.md)) still applies: build
from documented formats and observed behaviour, never from another tool's code or assets.

## Quick wins (days, high payoff)

| # | Idea | Who has it | Why it matters |
|---|---|---|---|
| 1 | **Import from Laragon / XAMPP** (`kiln import D:\laragon`): add their `www` projects with Add folder, offer a dump-and-import of each database, and offer to remove Laragon's `#laragon magic!` hosts lines once `.test` works. SPEC.md §6 already sketches it. | Nobody does it for kiln's competitors | The comparison posts send exactly these users. One command removes the biggest switching cost. |
| 2 | **New site from a template**: Laravel, WordPress, Symfony, blank PHP. Creates the folder, runs Composer or unpacks WordPress, creates a database and a MySQL user, and writes `.env` / `wp-config.php`. | Laragon (Quick app + AutoCreateDatabase), Herd | The most-loved Laragon feature. Also enables a "WordPress locally on Windows" guide. |
| 3 | **Xdebug switch per PHP version**: download the matching NTS x64 DLL from xdebug.org (pinned SHA-256), toggle it like other extensions, and add the `XDEBUG_*` lines to the AI guide. | Herd (Xdebug detection is a Pro feature) | Free where Herd charges. A common "how do I debug PHP on Windows" search. |
| 4 | **`.htaccess` warning**: when a site has `.htaccess` with rewrite rules beyond the usual front controller, say so in the site details and link to a guide on converting them. | — | Honest answer to the number-one objection from XAMPP and WampServer users, at little cost. |
| 5 | **winget, Scoop and Chocolatey packages** | XAMPP (Chocolatey) | Installs from package managers, and each listing is a backlink and a discovery channel. |

## Bigger features (weeks)

| # | Idea | Who has it | Notes |
|---|---|---|---|
| 6 | **Node.js per site**, like PHP: pick a version, honour `.nvmrc` / `package.json` `engines`, `node`/`npm` shims that follow the site. | Herd (Node included) | Laravel's Vite needs Node; today the posts say "install Node separately". Official Windows zips on nodejs.org have published SHA-256 sums. |
| 7 | **Share a site publicly** with a temporary tunnel: Cloudflare's `cloudflared tunnel --url` needs no account. | Herd/Valet (`share`), Laragon (ngrok) | Show work to clients and test webhooks. Must be clearly opt-in and easy to stop. |
| 8 | **PostgreSQL**, from EDB's official Windows binaries (zip), with a pinned catalog entry like MySQL. | Herd Pro, DDEV | Removes "MySQL only" from every comparison table. |
| 9 | **A Redis-compatible cache**. Redis has no official Windows build; Microsoft's Garnet (MIT) or Memurai's free developer edition are candidates. | Herd Pro, Laragon | Laravel queues and cache. Check licences before choosing. |
| 10 | **Database snapshots**: one-click export and restore per database, and an automatic dump before switching MySQL versions. | DDEV (`ddev snapshot`) | Safety net. Pairs well with #1. |
| 11 | **Laravel workers**: run a site's queue worker and scheduler as supervised processes that restart on code changes. | Herd Pro (partly) | Uses the existing supervisor. |
| 12 | **Code signing**: SignPath Foundation signs open-source projects for free. | Herd, XAMPP | Removes the SmartScreen warning that every post has to mention. |

## Probably not

- **Apache as a second web server.** It would answer the `.htaccess` objection fully, but it doubles the config
  templates and test surface. #4 covers most of the need for a fraction of the work.
- **macOS or Linux.** Herd, DDEV and native packages cover them; kiln's value is being Windows-first.
