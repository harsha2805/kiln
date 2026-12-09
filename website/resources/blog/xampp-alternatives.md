> **Disclosure:** I make kiln, one of the tools below. Facts about the other tools were checked on December 8,
> 2026, on their own sites; links are included so you can confirm them.

**In short:** XAMPP gives you one PHP version per install and makes you edit Apache config and the hosts file for
every site. If you want each project on its own PHP version with an automatic `.test` address and trusted HTTPS,
the free options on Windows are **kiln** (nginx) and **WampServer** (Apache); **Laravel Herd** is polished but puts
databases behind a $99-a-year Pro licence; **DDEV** suits Docker teams.

XAMPP is where most of us started with PHP. You install one package, press Start next to Apache and MySQL, and
`localhost` works. It's still a fine way to learn. But once you have more than one real project, its design starts
to get in the way. This guide covers why people move on, and which alternative fits which kind of developer.

## Why developers outgrow XAMPP

**One PHP version per install.** Each [XAMPP download](https://www.apachefriends.org/download.html) bundles a
single PHP version (the current builds are PHP 8.3, 8.4 and 8.5). When an old client project needs PHP 8.1
and a new one needs 8.4, you're installing XAMPP twice, or swapping the `php` folder and `httpd-xampp.conf` by
hand and hoping you remember to swap them back.

**Every site is `localhost/something`.** Out of the box, projects live at `localhost/project`. That breaks apps
that expect to be at the root of a domain, and cookies leak between projects. Giving a project its own name means
editing `httpd-vhosts.conf` and adding a line to `C:\Windows\System32\drivers\etc\hosts`, which needs
administrator rights, for every project.

**HTTPS is a project of its own.** XAMPP ships a self-signed certificate that browsers warn about. Making a trusted
certificate for each site name is manual work with OpenSSL and the Windows certificate store.

**The terminal and the browser disagree.** If you also installed PHP for Composer, or a second XAMPP, `php` in your
terminal may not be the PHP Apache uses. `composer install` checks the wrong extensions, and `php artisan migrate`
runs on the wrong version.

**Insecure defaults.** XAMPP is built for development, and it says so: the database `root` user has no password
until you set one. That's fine on a laptop at home, less fine on a shared office network.

## What a modern local stack does instead

The tools below fix those problems in roughly the same way:

- **Each folder becomes a site** with its own name (`shop.test`), with no vhost or hosts file to edit.
- **Several PHP versions run at once,** and each project picks one.
- **Trusted HTTPS** for every local name.
- **The terminal uses the same PHP as the site.**

## The alternatives

| | XAMPP | kiln | Laravel Herd | WampServer | Laragon | DDEV |
|---|---|---|---|---|---|---|
| **Price** | Free | Free, open source | Free; databases in Pro ($99/yr) | Free | $49/yr for commercial use | Free, open source |
| **Web server** | Apache | nginx | nginx | Apache | Apache or nginx | nginx or Apache |
| **PHP versions** | One per install | 8.1 to 8.5, per site | Several, per site | Several; per-vhost via FCGI | Several (switch from the menu) | Per project |
| **Site names** | Manual | Automatic `.test` | Automatic `.test` | Manual or wizard | Automatic `.test` | Automatic |
| **Trusted HTTPS** | Manual | Built in | Built in | Manual | Built in | Built in |
| **Database** | MariaDB | MySQL | Pro only | MySQL and MariaDB | MySQL | Any (containers) |
| **Platforms** | Windows, macOS, Linux | Windows | Windows, macOS | Windows | Windows | Windows, macOS, Linux |

### kiln

kiln is the tool I build. It's the shortest step from XAMPP if what you want is "XAMPP, but each project gets its
own name and PHP version, without editing config".

Drop a project folder into `www` and it's live at `name.test` within seconds. Laravel-style `public/` folders
are found on their own. Each site gets a PHP version from a dropdown (8.1 to 8.5 run side by side), every site
also answers over HTTPS with a certificate Windows trusts, and `php` and `composer` in any terminal follow the
site you're in. MySQL gets a generated password instead of an empty one, phpMyAdmin opens already logged in,
and Mailpit catches the email your sites send so nothing reaches real inboxes. Settings → Appearance switches between light, dark or follow Windows, and
can hide pages you don't use.

It installs for your account with no admin prompt. Turning on `.test` addresses and HTTPS each asks Windows once,
and so does putting kiln's `php` first on PATH if XAMPP's PHP is already on the system PATH.

What you give up coming from XAMPP:

- **No Apache.** kiln runs nginx, so `.htaccess` files are ignored. Laravel, Symfony and WordPress work as they
  are (requests fall back to `index.php`), but hand-written Apache rewrite rules need converting.
- **MySQL, not MariaDB.** Dumps move across fine for typical apps.
- **No Perl, Tomcat or FileZilla** like some XAMPP builds include.
- **Windows only**, and not code-signed yet, so SmartScreen asks once.

### Laravel Herd

[Herd](https://herd.laravel.com/) is a polished app from the Laravel team. The free version gives you PHP, nginx,
Node.js and automatic `.test` sites with a PHP version per site. Databases (MySQL, PostgreSQL, Redis), the mail
catcher and the debugging tools are in Herd Pro, at $99 a year. Setup on Windows needs administrator rights.

Good fit if you work mostly in Laravel and your employer pays for Pro.

### WampServer

[WampServer](https://sourceforge.net/projects/wampserver/) is the closest thing to XAMPP with more versions: Apache plus MySQL and
MariaDB, with extra PHP versions as add-ons that you switch between from the tray. With PHP running as FCGI, a
virtual host can use its own PHP version. Still Apache, so your `.htaccess` files keep working, and still more
manual than the tools above.

Good fit if you need Apache and want to stay close to what you know.

### Laragon

Laragon gives you automatic `.test` sites and quick switching between PHP versions, with Apache or nginx. It's
free for non-commercial use, but commercial use needs a licence from $49 a year, per
[its pricing page](https://laragon.org/pricing). See [Laragon alternatives](/blog/laragon-alternatives) for the
full story.

### DDEV (Docker)

[DDEV](https://ddev.com/) puts each project in containers, with its PHP version, web server and database described
in a config file the whole team shares. It's the most reproducible option and works on every platform, but it
needs Docker, and on Windows it's fastest with projects inside WSL2. Heavier than you need for a few personal
sites; ideal for teams.

## When XAMPP is still the right choice

- **You're learning PHP** and following a course that uses XAMPP. Stick with what the course shows.
- **You need Apache specifically**, with `.htaccess` behaviour identical to shared hosting.
- **You have one project** on one PHP version, and it works.
- **You need the same tool on macOS and Linux**, without Docker.

## Moving a project from XAMPP to kiln

1. Install kiln and let its first launch download PHP and MySQL.
2. Copy (or **Add folder**) your project from `C:\xampp\htdocs\project`. It's served at `project.test`.
3. Pick the project's PHP version in the Sites list. Turn on any extensions it needs on the PHP page.
4. Export the database from XAMPP's phpMyAdmin and import it in kiln's phpMyAdmin. Update the project's database
   settings with kiln's MySQL login (the app's Database page shows it).
5. If the project relies on `.htaccess` rewrites beyond "send everything to `index.php`", convert them to nginx
   rules.

You can keep XAMPP installed while you try this. kiln picks other ports if XAMPP is using 80 and 3306.

## Frequently asked questions

### Can XAMPP run more than one PHP version?

Not in one install. Each XAMPP download bundles a single PHP version (current builds are 8.3, 8.4 and 8.5), so
two versions means two installs or swapping folders by hand. kiln, Laravel Herd and WampServer run several
versions side by side.

### What is better than XAMPP for Laravel on Windows?

A stack that gives the project its own .test address and runs php artisan on the same PHP the site uses. kiln does
this for free; Laravel Herd does it too, with databases in its paid Pro version.

### Is there a free XAMPP alternative with automatic virtual hosts?

Yes. kiln serves every folder in www at name.test automatically, with no httpd-vhosts.conf or hosts file to
edit, and it is free and open source.

### Will my XAMPP projects work in kiln?

Most will. Copy the folder in or add it where it is, import the database through phpMyAdmin, and update the
database settings. Projects that rely on custom .htaccess rewrite rules need those rules converted to nginx,
because kiln doesn't run Apache.

### Is XAMPP safe to use?

For local development, yes, but its defaults are made for convenience: the database root user has no password
until you set one. Don't expose an XAMPP install to a network you don't trust.
