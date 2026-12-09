> **Disclosure:** I make kiln, one of the tools below. I've tried to be fair to every option, kiln's limits
> included. Prices and features were checked on December 8, 2026, from each project's own site; follow the links
> to confirm before you buy anything.

**In short:** Laragon is still free for personal use, but commercial use now costs $49 a year or $149 for a
lifetime licence. The closest free replacement on Windows is **kiln** (open source, automatic `.test` sites, a PHP
version per site). **Laravel Herd** is the most polished paid option, **XAMPP** and **WampServer** suit Apache
users, and **DDEV** suits teams that use Docker.

For years Laragon was the easy answer for PHP on Windows: fast, portable, and free. Since its maintainer
[announced a paid licensing model](https://github.com/leokhoa/laragon/discussions/960) at the end of 2024, that
answer comes with conditions. If you use Laragon for client work, or you just want a tool whose licence won't
change under you, this guide covers the alternatives worth your time.

## Is Laragon still free?

For non-commercial use, yes. According to [Laragon's pricing page](https://laragon.org/pricing):

- **Unlicensed use is allowed for non-commercial purposes**, but a licence reminder pops up when Laragon starts,
  and the unlicensed version gets no automatic updates.
- **Commercial use needs a licence.** It costs $49 a year or $149 for a lifetime licence (one device each, with
  two-device and team options). Freelance and agency work counts as commercial.
- **Laragon 6 stays free.** The maintainer's announcement says "Laragon 6 remains free and available", so the
  old version is still an option if you're happy without new features or fixes.

Nobody should begrudge a solo developer getting paid. $49 a year is fair for a tool you use every day. But if
you're a student, between jobs, on a team that has to justify every licence, or you prefer open-source tools
you can audit, the alternatives below are worth a look.

## What to look for in a replacement

Laragon got popular because it does a few things very well. A good replacement should match these:

1. **Automatic sites.** A folder in `www` becomes `folder.test`, without editing vhost files.
2. **Several PHP versions.** Ideally one per project, not one global version you switch back and forth.
3. **Local HTTPS** that browsers trust.
4. **MySQL or MariaDB**, plus a database UI.
5. **A terminal that matches the site.** `php artisan` should run the same PHP the browser gets.
6. **Little friction from Windows:** few admin prompts, no fighting with antivirus or the hosts file.

## The alternatives at a glance

| Tool | Price | Web server | PHP per site | .test + HTTPS | Database |
|---|---|---|---|---|---|
| **kiln** | Free, open source (Apache 2.0) | nginx | Yes, picked per site | Yes, both built in | MySQL (free) |
| **Laravel Herd** | Free; Pro $99/year | nginx | Yes (site isolation) | Yes, both built in | MySQL, Postgres, Redis in Pro |
| **XAMPP** | Free, open source | Apache | No, one PHP per install | Manual setup | MariaDB |
| **WampServer** | Free | Apache | Menu switch; per-vhost with FCGI | Manual setup | MySQL and MariaDB |
| **DDEV (Docker)** | Free, open source | nginx or Apache | Yes, per project | Yes, both built in | Any, in containers |
| **Laragon 6** | Free (old version) | Apache or nginx | Several (switch from the menu) | Yes | MySQL |

## 1. kiln: free, open source, made to replace Laragon

kiln is the tool I build, so weigh this section accordingly. It started as a Laragon replacement for my own
projects, which is why it maps onto the same workflow closely.

- **A folder is a site.** Drop a folder into `www` and it's live at `name.test` a few seconds later, subdomains
  included. Projects kept elsewhere join with **Add folder**. There is no hosts file to edit: kiln answers
  `*.test` lookups itself after one Windows approval.
- **PHP per project.** Install PHP 8.1 to 8.5 side by side and pick one per site from a dropdown.
- **The terminal follows the site.** `php` and `composer` in any terminal run the PHP version of the folder
  you're in, with the same `php.ini` and extensions the site is served with. `cd` into a PHP 8.2 project and
  `php -v` says 8.2.
- **Trusted HTTPS.** kiln's local certificate authority can only sign local names (`*.test`, `*.localhost`), so
  it can't be misused to fake a real website. Turning HTTPS off removes it from Windows.
- **No admin prompt to install.** It installs for your account. `.test` addresses and HTTPS each ask Windows
  once, when you turn them on. If another PHP (Laragon's, XAMPP's) is on the system PATH, putting kiln's `php`
  first asks for admin once too.
- **Your look:** light, dark or follow Windows, five accent colours, compact rows, and pages you don't use
  hidden (Settings → Appearance).
- **Extras:** phpMyAdmin (already logged in), Mailpit to catch outgoing mail, SQL Server drivers for PHP, a
  `kiln` command line for everything, and an "AI guide" per site that tells coding agents (Claude Code, Codex,
  Cursor, Copilot) how the site runs on your machine.

**Its limits, honestly:**

- **nginx only.** There is no Apache, so `.htaccess` files are ignored. Laravel, Symfony and WordPress (pretty
  permalinks included) work out of the box because every request falls back to `index.php`, but custom Apache
  rewrite rules need translating to nginx.
- **Windows 10 and 11 only**, 64-bit.
- **MySQL only** for databases today: no PostgreSQL or Redis yet.
- **Not code-signed yet**, so Windows SmartScreen warns the first time you run the installer.
- It's younger than the others, with a smaller community.

**Best for:** Laragon users who want the same "drop a folder in `www`" workflow, free, with per-site PHP.

## 2. Laravel Herd: polished, made by the Laravel team

[Herd](https://herd.laravel.com/) is a native app from the company behind Laravel. On Windows it ships PHP,
nginx, Node.js and `.test` DNS for free, and you can pin a PHP version per site. It's very polished, and the
Laravel tooling (installer, Forge integration) is first class.

The catch is that databases are in **Herd Pro**: MySQL, PostgreSQL, Redis, the mail catcher and the debugging
tools need the $99-a-year licence. The free version expects you to bring your own database. Herd's
[Windows docs](https://herd.laravel.com/docs/windows) also say setup needs administrator rights, to install a
helper service.

**Best for:** Laravel developers whose company pays for Pro, or who already run their database elsewhere.

## 3. XAMPP: the classic

[XAMPP](https://www.apachefriends.org/) from Apache Friends bundles Apache, MariaDB, PHP, Perl and phpMyAdmin
with a small control panel. It's free, it works on Windows, macOS and Linux, and almost every PHP tutorial from
the last 15 years mentions it.

It's also the furthest from Laragon's convenience. Each XAMPP download comes with **one PHP version** (current
builds are 8.3, 8.4 and 8.5), so running two versions means two installs, or swapping folders by hand.
Virtual hosts, `.test` names and HTTPS are all manual: edit `httpd-vhosts.conf`, edit the hosts file as
administrator, make your own certificates.

**Best for:** single-project setups, teaching, and anything that really needs Apache and `.htaccess`. There's
a full guide to [XAMPP alternatives](/blog/xampp-alternatives) if you're leaving it.

## 4. WampServer: Apache with more control

[WampServer](https://sourceforge.net/projects/wampserver/) is a free, Windows-only Apache stack with both MySQL and MariaDB.
Additional PHP versions install as add-ons, and you switch the active version from the tray menu. With PHP
running as FCGI, it can also give individual virtual hosts their own PHP version, which takes a bit of setup.

**Best for:** developers who want Apache, like a tray menu with every switch exposed, and don't mind manual
configuration.

## 5. DDEV and Docker-based setups

[DDEV](https://ddev.com/) runs each project in Docker containers with its own PHP version, web server and
database, defined in a config file you commit. Every developer on the team gets the same environment, on
Windows, macOS or Linux.

The trade-off is weight and speed on Windows. You need Docker (Docker Desktop, which needs a paid subscription
at larger companies, or an alternative), and file access is fastest only when the project lives inside WSL2.
For one developer with a few PHP sites it's a lot of machinery; for a team that has to match production, it's
the most reproducible option.

**Best for:** teams, projects that depend on specific services, and anyone already comfortable with Docker.

## 6. Staying on Laragon 6

If Laragon 6 does everything you need, staying put is a legitimate choice: it's free and familiar. Keep in mind
that it won't get fixes or new features, so it'll fall further behind over time.

## Moving your sites from Laragon to kiln

You can do this without stopping Laragon first. kiln runs alongside it and picks free ports if 80 and 3306 are
taken.

1. **Install kiln** from the [download page](/download). It installs for your account, without an admin prompt.
   On first launch it asks for a folder and the PHP and MySQL versions you want, then downloads them (about
   300 MB) from their publishers.
2. **Point it at your projects.** Keep them in `D:\laragon\www` and add each one with **Add folder** in the app,
   or move them into kiln's own `www`. Added folders stay exactly where they are.
3. **Pick each site's PHP version** in the Sites list. Install any extra versions from the PHP page.
4. **Move your databases** with a normal dump and import: export from Laragon's MySQL with `mysqldump` (or
   HeidiSQL), then import through kiln's phpMyAdmin or the `mysql` client. Update each project's `.env` with
   kiln's MySQL login, which the app's Database page shows (or run `kiln db creds`).
5. **Turn on `.test` addresses and HTTPS** in Settings once you're ready to stop Laragon. Entries Laragon added
   to your hosts file still take priority, so remove them once you've switched.

## Which one should you pick?

- **You want Laragon's workflow, free:** kiln.
- **You build Laravel apps and will pay for convenience:** Laravel Herd Pro.
- **You need Apache and `.htaccess`:** XAMPP or WampServer.
- **Your team needs identical environments:** DDEV.
- **Laragon is fine and you use it for personal projects:** keep using it, or buy a licence and support the
  developer.

Whichever you choose, try it on one project before moving everything. Most of these tools, kiln included, can
run next to Laragon while you decide.

## Frequently asked questions

### Is Laragon free in 2026?

For non-commercial use, yes: unlicensed use is allowed, with a licence reminder at startup and no automatic
updates. Commercial use, including freelance and agency work, needs a licence from $49 a year or $149 for
lifetime use on one device, according to laragon.org/pricing.

### What is the best free alternative to Laragon?

For the same "drop a folder in www and get a .test site" workflow, kiln is free and open source for any use,
including commercial work, and adds a PHP version per site. XAMPP and WampServer are also free but need manual
virtual host setup.

### Can I run kiln and Laragon at the same time?

Yes. kiln picks other ports if Laragon is already using 80 and 3306, and entries Laragon added to the hosts file
keep working. Stop Laragon and remove its hosts entries once you have moved over.

### Is Laragon 6 still available?

Yes. The maintainer's announcement says Laragon 6 remains free and available. It doesn't get fixes or new
features, so it falls further behind over time.

### Does kiln support Apache like Laragon?

No. kiln runs nginx only, so .htaccess files are not read. Laravel, Symfony and WordPress work unchanged, but
custom Apache rewrite rules need converting to nginx.
