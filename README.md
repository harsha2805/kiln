<p align="center">
  <a href="https://kiln.holostack.in">
    <img src="website/public/img/icon.png" width="104" height="104" alt="kiln logo">
  </a>
</p>

<h1 align="center">kiln</h1>

<p align="center">
  <b>Every project folder, served.</b><br>
  nginx, PHP and MySQL for Windows. Drop a folder into <code>www</code> and it's live at <code>name.test</code>
  seconds later, on the PHP version it needs, over trusted HTTPS.
</p>

<p align="center">
  <a href="https://github.com/harsha2805/kiln/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/harsha2805/kiln?style=for-the-badge&label=release&color=A84726"></a>
  <a href="https://github.com/harsha2805/kiln/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/harsha2805/kiln/total?style=for-the-badge&label=downloads&color=D9773F"></a>
  <a href="LICENSE"><img alt="License: Apache 2.0" src="https://img.shields.io/badge/license-Apache%202.0-2E7D32?style=for-the-badge"></a>
  <img alt="Windows 10 and 11" src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4?style=for-the-badge&logo=windows11&logoColor=white">
  <img alt="Written in Go" src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white">
  <a href="https://github.com/sponsors/harsha2805"><img alt="Sponsor" src="https://img.shields.io/badge/sponsor-%E2%9D%A4-EA4AAA?style=for-the-badge&logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://kiln.holostack.in/download"><b>⬇️ Download for Windows</b></a>
  &nbsp;·&nbsp;
  <a href="https://kiln.holostack.in/download/portable">Portable zip</a>
  &nbsp;·&nbsp;
  <a href="https://kiln.holostack.in">Website</a>
  &nbsp;·&nbsp;
  <a href="https://kiln.holostack.in/changelog">Changelog</a>
  &nbsp;·&nbsp;
  <a href="https://kiln.holostack.in/blog">Guides</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="website/public/img/dashboard-dark.png">
    <img src="website/public/img/dashboard-light.png" width="860" alt="The kiln dashboard: sites with their addresses, PHP versions and AI guide switches">
  </picture>
</p>

## ✨ Highlights

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>📂 Drop a folder, get a site</h3>
      Every folder in <code>www</code> is served at <code>name.test</code> within seconds, subdomains included.
      Projects kept elsewhere join with <b>Add folder</b>. No hosts file, no vhost to write.
    </td>
    <td width="50%" valign="top">
      <h3>🐘 PHP per project</h3>
      Run PHP 8.1 to 8.5 side by side and pick one per site. In any terminal, <code>php</code> and
      <code>composer</code> follow the site you're in.
    </td>
  </tr>
  <tr>
    <td valign="top">
      <h3>🔒 Trusted HTTPS</h3>
      A local certificate authority Windows trusts, limited to local names. No browser warnings, no admin
      rights.
    </td>
    <td valign="top">
      <h3>🗄️ MySQL and SQL Server</h3>
      MySQL with a generated password, and Microsoft's <code>sqlsrv</code> / <code>pdo_sqlsrv</code> for every
      PHP version in one command. Mailpit catches every email your sites send.
    </td>
  </tr>
  <tr>
    <td valign="top">
      <h3>🤖 AI guide</h3>
      Tells Claude Code, Codex, Cursor and Copilot how each site runs here: URL, PHP, database, logs and
      what not to touch.
    </td>
    <td valign="top">
      <h3>🛡️ Verified and private</h3>
      Servers come from their publishers, checked against pinned SHA-256 hashes. Signed updates, no telemetry.
    </td>
  </tr>
</table>

## 🚀 Install

Download `kiln_setup_<version>.exe` from **[kiln.holostack.in](https://kiln.holostack.in)** and run
it. It installs for your account only (no admin prompt) into the folder you pick (`C:\kiln` by default), adds
`kiln` to your PATH, and puts kiln's `php` and `composer` first. Your sites, servers and databases go in that
same folder: the first launch suggests it for the stack, asks which PHP and MySQL versions to run, then downloads and
starts them.

> [!NOTE]
> kiln isn't code-signed yet, so Windows may say "Windows protected your PC" the first time. Choose
> **More info → Run anyway**. Each release's `SHA256SUMS.txt` lists the files' hashes, and every release is built
> and tested by GitHub Actions from a tagged commit ([release.yml](.github/workflows/release.yml)).

The app checks for updates once a day and installs one only when you click **Update now** (Settings → Updates).
Uninstalling keeps your stack folder with its sites and databases. Prefer no installer? Take the
[portable zip](https://kiln.holostack.in/download/portable).

## 🖥️ Desktop app

`kiln-app.exe` lives in the tray. Left-click opens the dashboard; closing the window keeps it running in the
tray; "Stop servers and quit" ends everything. Choosing a folder that already has a `stack.toml` adopts that stack.

The sidebar always shows whether the servers run, with Start or Stop, and one slot per server: filled while it
runs, an outline when stopped, hatched when it keeps crashing.

- **Sites:** pick each site's PHP version and switch its AI guide on. Click its address to open it in the browser,
  its folder name to open the folder, or the terminal icon for a terminal with its PHP ready. Click a site for its details: address, PHP, AI guide, the database its `.env` uses
  (open it in phpMyAdmin, or give the site a MySQL user of its own) and logs.
- **PHP:** each installed version with the sites that use it, its settings and extensions (php.ini), its error log
  and Restart; versions to install or remove, and the SQL Server extensions.
- **Database:** turn MySQL on or off, the MySQL login (show or copy the generated password, after Windows Hello or
  your Windows password; Settings → Privacy can turn that check off), MySQL versions (switch
  with Use; each version keeps its own databases) and phpMyAdmin, which opens at `phpmyadmin.test` (or
  `phpmyadmin.localhost`) already logged in.
- **Mail:** Mailpit, which catches the mail your sites send (and PHP's `mail()`), so none reaches real inboxes: the
  newest messages, the unread count in the sidebar, the SMTP settings (`127.0.0.1:1025`) and its inbox at
  `127.0.0.1:8025`. A site's details can point its `.env` at it.
- **Logs:** every server and site log, followed live.
- **Settings:** `.test` addresses, HTTPS, start servers with the app, open at sign-in, appearance, updates, nginx
  and its versions, and resetting the column widths.

Drag the edge of the sidebar, the site details or the log list to make it wider or narrower (or focus the edge
and use the arrow keys); kiln remembers the widths, and double-clicking an edge puts it back. Anything that
removes or switches something asks first, in kiln's own dialog.

Settings → Appearance sets the look: light, dark or follow Windows; an accent colour (orange, amber, blue, violet
or pink) for the buttons you press; and compact, comfortable or spacious rows (compact puts each site on one line).
It can also hide what you don't use, VS Code style: the server list, the PHP, Database, Mail or Logs pages, and
the site list's PHP, AI guide or terminal column. Right-clicking the sidebar or the site list header does the same.

It is plain HTML/CSS/JS served on 127.0.0.1 behind a per-launch token and shown in a WebView2 window; without
WebView2 it opens in the browser.

## ⌨️ Command line

```powershell
kiln init        # downloads nginx/PHP/MySQL (sha256-verified), picks free ports, writes stack.toml + www\hello
kiln pkg list    # available and installed server versions
kiln pkg install php 8.3
kiln pkg install ext sqlsrv pdo_sqlsrv   # SQL Server for PHP (php.net builds leave it out)
kiln pkg install phpmyadmin              # served at phpmyadmin.test while MySQL runs
kiln pkg install mailpit                 # catches mail on 127.0.0.1:1025, inbox at 127.0.0.1:8025
kiln up          # renders etc\ and starts everything in the background
kiln status
kiln sites       # URLs, e.g. http://hello.localhost:8080
kiln project add E:\clients\acme   # serve a folder outside www, as acme (--name to pick; also: remove, list)
kiln reload      # after editing stack.toml (folders in www\ are picked up on their own)
kiln logs nginx -f
kiln db creds    # generated MySQL root password
kiln dns on      # <site>.test addresses for every program (one admin prompt; off / status)
kiln https on    # trusted HTTPS for every site (Windows asks once; off / status)
kiln guide add   # AI guide for coding agents in the current site's folder (also: remove, show)
kiln terminal hello   # PowerShell in a site's folder; php and composer run its PHP
kiln shims       # is kiln's php first on PATH? (`shims fix` puts it there)
kiln doctor
kiln down
```

`kiln up --foreground` runs in the terminal instead (Ctrl+C stops everything).

Servers are downloaded on demand from their publishers (windows.php.net, nginx.org, cdn.mysql.com) and checked
against the SHA-256 pins in `internal/packages/catalog.json`. To reuse builds you already have, pass
`init --bin D:\laragon\bin`. kiln runs alongside other local stacks, and `init` moves to free ports when 80
and 3306 are taken.

## 🐘 PHP and Composer in terminals

`php` and `composer` in any terminal run the PHP of the site you're in, with kiln's `php.ini` and extensions,
so `php artisan migrate` or `composer install` match what the site is served with:

```powershell
cd D:\kiln\www\shop; php -v     # PHP 8.5, because shop runs on 8.5
cd ..\blog; composer install        # PHP 8.3 for blog
$env:KILN_PHP = "8.4"; php -v   # force one version
```

Setup puts kiln's `shims` folder (`php.exe`, `composer.exe`) first on your PATH. They read the site list
kiln writes on every reload, so changing a site's PHP in the app changes it in terminals too. `composer` runs
a pinned Composer (SHA-256 checked), downloaded the first time you use it.

> [!TIP]
> Another PHP on the **system** PATH (Laragon, XAMPP, a Composer-Setup install) comes before every user PATH
> entry. The sites list then says so and **Fix** moves kiln's first (one administrator prompt);
> `kiln shims fix` does the same. The terminal icon on each site opens PowerShell there with the right PHP
> either way.

## 🌐 .test addresses

Sites always answer at `http://<name>.localhost`, which needs no setup but only works in browsers and curl:
Windows itself doesn't resolve `*.localhost`, so PHP, Postman and most CLI tools can't reach it. Turning on
**.test addresses** (Settings, the one-time question on the Sites tab, or `kiln dns on`) fixes that:

- Windows asks for administrator approval once, to add a Name Resolution Policy rule that sends only `*.test`
  lookups to `127.0.0.1`. Nothing else changes: real domains are never affected, and hosts-file entries
  (Laragon's, for example) still win.
- While the servers run, kiln answers those lookups itself, so every site and subdomain
  (`api.my-app.test`) works the moment its folder appears. There is no hosts file to edit per site.
- `stack.toml` records it as `services.dns = "on"`, and site URLs switch to `<name>.test`. Turning it off
  removes the rule again (one more prompt).

## 🔒 HTTPS

Turn on **HTTPS** in Settings (or `kiln https on`) and every site also answers at `https://`, with a
certificate Windows trusts: Edge, Chrome, curl.exe and PowerShell show no warnings. Plain `http://` keeps working.

- kiln makes a certificate authority for your Windows account in `%LOCALAPPDATA%\kiln\ca`, and Windows asks
  you once to trust it. No administrator rights are needed.
- The CA can only sign local names: `*.localhost`, your TLD (`*.test`) and loopback addresses. Even a stolen CA
  key can't produce a certificate for a real website.
- Each site gets its own certificate (`name.test`, `*.name.test`, `name.localhost`, `*.name.localhost`), reissued
  when its names change and before it expires. New folders get one automatically.
- The landing page publishes the CA's empty revocation list, so strict Windows clients (curl.exe) can finish
  their revocation check.
- PHP, Node and Python keep their own trust lists. From code, call the `http://` address, or point the tool at
  `ca.crt`. The AI guide tells agents the same.
- Port 443 is used unless another program holds it; then kiln picks 8443 or another free port.
- Turning HTTPS off, or uninstalling kiln, removes the CA from Windows and deletes it.

## 🤖 AI guide

AI coding agents don't know how a project runs on this machine, so they guess: the wrong `php`, a php.ini-less
PHP without extensions, `artisan serve` next to a site that is already served, database settings from nowhere.
The **AI guide** switch on each site (or `kiln guide add`) fixes that:

- `.kiln/ai-guide.md` gets this machine's details: site URL, the exact PHP build and how to run it and
  Composer with the stack's php.ini, extensions that didn't load, the database `.env` points at and whether its
  driver is loaded, log files, kiln commands, and what not to touch. The folder ignores itself in git, and
  kiln rewrites the guide on every start and reload, so it follows PHP version, port and path changes.
  Passwords are never written; it says to run `kiln db creds`.
- `AGENTS.md` (read by Codex, Cursor, Copilot and others) gets a short pointer to that file, and `CLAUDE.md`
  imports `AGENTS.md` for Claude Code. Both are safe to commit. kiln only edits between its
  `<!-- kiln:begin -->` markers, and turning the guide off removes exactly what it added.

## 🗂️ Layout

| Path | What |
|---|---|
| `stack.toml` | the stack's config |
| `www\<site>\` | projects; `.kiln.toml` inside one overrides docroot, PHP version, aliases |
| `[projects]` in `stack.toml` | project folders kept outside `www`, by the name each is served under |
| `etc\` | generated config, rewritten on every render; don't edit |
| `etc-custom\nginx\*.conf` | your own nginx config, included and never touched |
| `etc-custom\php\8.3\php.ini` | the full php.ini of PHP 8.3, every extension listed; change it in Servers > php.ini or edit it freely |
| `data\` | MySQL data, caught mail (`mailpit\`), daemon state, `secrets.toml` |
| `logs\` | `kiln.log`, `nginx-error.log`, `php-8.3-error.log`, `mysql.log`, `mailpit.log`, `sites\*.access.log` |

### PHP settings

Sites on the same PHP version share one php.ini, as in Laragon or Herd. Change settings at the level you need:

| For | Where | Applies |
|---|---|---|
| one site | `.user.ini` in the site's docroot (`public\` for Laravel) | within seconds, no reload |
| every site on one PHP version | Servers > **php.ini** (`etc-custom\php\<version>\php.ini`) | PHP restarts when you save |
| every PHP version | `[php.ini]` in `stack.toml` (wins over each version's php.ini) | after Reload |

Servers > **php.ini** opens a settings form for that PHP version: errors, upload and memory limits, time zone,
OPcache and sessions in plain words, a switch for every extension, and everything else the file sets. It checks
values as you type (`256M`, a real time zone, a post limit at least as large as the upload limit), saves nothing
until you press Save, asks before closing with unsaved changes, and restarts that PHP version when you save. It
edits the same file in place, keeping your comments; the arrow button beside it opens the file as text instead.

Each PHP version's php.ini is a whole php.ini, built the first time from PHP's own `php.ini-development` with
kiln's development settings. Every extension in that version's `ext` folder is listed under "Dynamic
Extensions": remove the `;` in front of `extension=gd` to turn it on, add one to turn it off, and save. kiln
sets `extension_dir`, `error_log`, the temp folders and `session.save_path` itself, since they point into its
folders. `php.extensions` in `stack.toml` is what a PHP version's php.ini starts with. Delete the file to start
over.

`.user.ini` covers per-site settings like `memory_limit`, `upload_max_filesize`, `post_max_size` and
`max_execution_time`. Extensions and opcache are set per PHP version.

## 🛠️ Build from source

Requires Go 1.27+.

```powershell
.\build.ps1 -Version 0.1.0     # dist\kiln.exe (CLI), dist\kiln-app.exe (tray + window), dist\shims\
go test ./...
```

- [docs/SPEC.md](docs/SPEC.md): design and roadmap · [docs/PLAN.md](docs/PLAN.md): how it is built
- [docs/RELEASING.md](docs/RELEASING.md): releases (installer, portable zip, signed update feed)
- [docs/WEBSITE.md](docs/WEBSITE.md): the website at kiln.holostack.in, a small Laravel app in [`website/`](website/)
- [CHANGELOG.md](CHANGELOG.md): what changed in each version

kiln is a clean-room project, designed from observable behavior and the public documentation of the
servers it runs. No code, templates or assets from closed-source tools are used.

## 🔐 Privacy

kiln has no telemetry. It connects to the internet only to check for updates once a day
(`https://kiln.holostack.in/latest.json`, sending just its version; turn it off in Settings → Updates), to
download an update from GitHub when you click Update now, and to download nginx, PHP, MySQL, phpMyAdmin, Mailpit
and Composer from their publishers when you install them. Details: [kiln.holostack.in/privacy](https://kiln.holostack.in/privacy).

## ⭐ Star history

<a href="https://www.star-history.com/#harsha2805/kiln&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=harsha2805/kiln&type=Date&theme=dark">
    <img alt="Star history of harsha2805/kiln" src="https://api.star-history.com/svg?repos=harsha2805/kiln&type=Date">
  </picture>
</a>

## 📄 License

[Apache License 2.0](LICENSE), by Harsha ([HoloStack](https://holostack.in)). Use it, change it and ship it, in
open or closed projects. If you redistribute kiln or a modified version, keep the [NOTICE](NOTICE) file with
its credit and say what you changed. Releases up to 0.2.5 were published under the MIT license.

The license covers the code, not the name: a fork you distribute should go by its own name and logo, not
"kiln".

kiln downloads nginx (BSD), PHP (PHP License), MySQL (GPLv2), phpMyAdmin (GPLv2), Mailpit (MIT) and Composer
(MIT) from their publishers at run time; none of them are bundled.

<p align="center">
  <sub>Made by <a href="https://github.com/harsha2805">Harsha</a> · <a href="https://holostack.in">HoloStack</a>
  · <a href="https://github.com/sponsors/harsha2805">Sponsor the work ❤️</a></sub>
</p>
