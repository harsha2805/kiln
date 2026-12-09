> **Disclosure:** I make kiln, one of the options below. Facts about the other tools were checked on December 8,
> 2026, on their own sites, and each one is linked so you can confirm it.

**In short:** for most Windows PHP developers, the best setup is one that gives every project its own address
and PHP version without hand-editing config. **kiln** does that for free (nginx, PHP 8.1 to 8.5, MySQL).
**Laravel Herd** is the most polished, with databases in its paid Pro version. **XAMPP** is still the simplest for
learning, **WampServer** suits Apache users, **DDEV** suits Docker teams, and **WSL2** suits developers who want
Linux tools. The right pick depends on what you build, so this guide goes by situation.

## What "local development environment" means on Windows

A local PHP environment is the set of programs that let you run a PHP site on your own computer before it goes
live: a **web server** (nginx or Apache), **PHP** itself, usually a **database** (MySQL, MariaDB, PostgreSQL),
and the glue that ties them together, such as site addresses, HTTPS and a terminal that uses the right PHP.

On Windows you have four ways to get there:

1. **A native bundle** that runs Windows builds of everything: kiln, Laravel Herd, Laragon, XAMPP, WampServer.
2. **Containers**, with Docker: DDEV, Laravel Sail, plain Docker Compose.
3. **WSL2**, which runs a real Linux inside Windows, where you install PHP with `apt`.
4. **PHP on its own**, with `php -S` or `php artisan serve` for one project at a time.

## The options at a glance

| Option | Type | Price | PHP per project | Site addresses | Database included |
|---|---|---|---|---|---|
| **kiln** | Native | Free, open source | Yes | Automatic `.test` + HTTPS | MySQL |
| **Laravel Herd** | Native | Free; Pro $99/year | Yes | Automatic `.test` + HTTPS | In Pro |
| **Laragon** | Native | Free non-commercial; $49/year commercial | Menu switch, profiles | Automatic `.test` | MySQL |
| **XAMPP** | Native | Free, open source | No, one per install | Manual | MariaDB |
| **WampServer** | Native | Free | With FCGI per vhost | Manual or wizard | MySQL, MariaDB |
| **DDEV** | Docker | Free, open source | Yes | Automatic + HTTPS | Any |
| **WSL2** | Linux VM | Free | With extra tooling | Manual | Any you install |
| **`php -S`** | PHP only | Free | Whichever `php` you run | `localhost:port` | None |

## The best pick for each situation

### You're learning PHP

**XAMPP**, or whatever your course uses. One installer, a control panel with Start buttons, and endless tutorials
that assume it. You won't need several PHP versions yet. When you start your second real project, look at the
next sections.

### You work on several projects with different PHP versions

**kiln** or **Laravel Herd.** Both give each site its own PHP version and an automatic `.test` address.

- **kiln** is free and open source for any use, includes MySQL, phpMyAdmin and Mailpit, and makes `php` and
  `composer` in your terminal follow the project you're in. It installs without an admin prompt. It's nginx only
  and Windows only.
- **[Herd](https://herd.laravel.com/)** is very polished and made by the Laravel team. PHP, nginx, Node.js and
  `.test` addresses are free; MySQL, PostgreSQL, Redis and the mail and debugging tools need Pro at $99 a year.

See [how to run multiple PHP versions on Windows](/blog/multiple-php-versions-windows) for what these tools do
under the hood.

### You build Laravel apps

All of the native tools work. Laravel's own [installation guide](https://laravel.com/docs/installation)
suggests php.new (a script that installs PHP and Composer) or Herd. kiln finds Laravel's `public/` folder on its
own and runs `artisan` on the site's PHP version. The full comparison is in
[how to set up Laravel on Windows](/blog/laravel-on-windows).

### Your project needs Apache and `.htaccess`

**XAMPP** or **[WampServer](https://sourceforge.net/projects/wampserver/)**, or Laragon in Apache mode. Shared
hosting usually runs Apache, and if your project depends on custom `.htaccess` rules, matching that locally avoids
surprises. kiln and Herd run nginx, which ignores `.htaccess` (Laravel, Symfony and WordPress still work, because
requests fall back to `index.php`).

### Your team needs identical environments

**[DDEV](https://ddev.com/)** or Docker Compose. Every service is defined in a file you commit, so everyone runs
the same PHP, database and extensions as production. On Windows you need Docker (Docker Desktop needs a paid
subscription at larger companies) and the best file performance comes from keeping projects inside WSL2.

### You want Linux tools, or deploy to Linux

**WSL2.** Install Ubuntu from the Microsoft Store, then PHP, nginx and MySQL with `apt`, exactly as on a server.
Windows browsers reach it at `localhost`. The catch: projects should live in the Linux file system for speed, and
custom domains and HTTPS are up to you.

### You use AI coding agents

Agents like Claude Code, Codex and Cursor run commands in your terminal, so they inherit whatever `php` comes
first on `PATH`, and they often start `artisan serve` next to a site that's already running. kiln's AI guide
writes each site's real setup into an `AGENTS.md` pointer that those agents read. More in
[how to make AI coding agents use your local PHP setup](/blog/ai-coding-agents-local-php).

### You only need to try one script

PHP alone. Download it from windows.php.net, then run `php -S localhost:8000` in the folder. No installer, no
services. [How to install PHP on Windows](/blog/install-php-windows) walks through it.

## What to check before you choose

- **Price for your use.** Laragon's licence and Herd's Pro tier depend on what you do and which features you need.
- **Web server.** nginx or Apache, depending on your hosting and `.htaccess`.
- **PHP versions.** Does each project get its own, or do you switch one global version?
- **Terminal.** Does `php -v` in a project's folder match the site? This is the most common source of "works in
  the browser, fails in Composer".
- **Admin prompts and antivirus.** Tools that edit the hosts file or install services need administrator rights.
- **Database.** Is it included, and is it the one production uses?

## Frequently asked questions

### What is the best local server for PHP on Windows?

It depends on the work. For several projects on different PHP versions, kiln (free) and Laravel Herd (paid
databases) give each project its own PHP and a .test address. For learning or Apache-specific projects, XAMPP is
the simplest. For teams that need identical environments, DDEV with Docker.

### Is XAMPP still good in 2026?

For learning and single projects, yes: it's free, simple and widely documented. It ships one PHP version per
install and needs manual virtual hosts, so developers with several projects usually move to kiln, Herd, Laragon or
WampServer.

### Do I need Docker for PHP development on Windows?

No. Native tools like kiln, Herd, XAMPP and WampServer run Windows builds of PHP, nginx or Apache and MySQL
directly. Docker helps when a team needs identical environments or services that have no Windows build.

### Is WSL2 better than a native Windows PHP stack?

WSL2 is closer to a Linux server and suits developers who prefer Linux tools. Native stacks are simpler to set up,
work with files anywhere on your Windows drives, and need no virtual machine. Both are fine; pick the one that
matches how you deploy.

### Which local PHP environment is free for commercial use?

kiln, XAMPP, WampServer, DDEV and WSL2 are free for commercial use. Laravel Herd is free without databases, and
Laragon needs a paid licence for commercial work.
