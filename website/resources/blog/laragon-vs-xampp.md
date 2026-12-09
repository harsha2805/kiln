> **Disclosure:** I make kiln, the third column in this comparison. Facts about Laragon and XAMPP were checked
> on December 8, 2026, on [laragon.org](https://laragon.org/pricing) and
> [apachefriends.org](https://www.apachefriends.org/download.html).

**Short answer:** Laragon is more convenient than XAMPP: sites get `.test` names on their own, switching PHP
versions takes a click, and HTTPS is built in. XAMPP is simpler, runs on every platform, and is free for any use,
while Laragon now needs a paid licence for commercial work. If you want Laragon's convenience under an
open-source licence, with a PHP version per site, that's the gap kiln fills.

## Side by side

| | Laragon | XAMPP | kiln |
|---|---|---|---|
| **Price** | Free for non-commercial use; commercial licence $49/year or $149 lifetime | Free | Free |
| **Licence** | Proprietary | Open source | Open source (Apache 2.0) |
| **Platforms** | Windows | Windows, macOS, Linux | Windows 10 and 11 |
| **Web server** | Apache or nginx | Apache | nginx |
| **Database** | MySQL | MariaDB | MySQL |
| **PHP versions** | Several, switched from the menu | One per install (8.3, 8.4 or 8.5 builds) | 8.1 to 8.5 side by side |
| **PHP per site** | Through [profiles](https://laragon.org/docs/profile), which switch the whole stack | No | Yes, a dropdown per site |
| **Site addresses** | Automatic `name.test` (hosts file) | `localhost/name`; vhosts by hand | Automatic `name.test` (own DNS, subdomains too) |
| **HTTPS** | Built in | Self-signed by default; trusted certs by hand | Built in, trusted by Windows |
| **Admin rights** | For hosts file changes | To edit the hosts file | None to install; one approval each for `.test` and HTTPS (and for PATH if another PHP is on the system PATH) |
| **Terminal PHP** | Laragon's terminal | Whatever `php` is on PATH | Follows the site you're in |
| **Updates** | Automatic with a licence | Download a new install | Signed, in-app, when you click Update |

## Price and licence

This is the biggest change in recent years. In December 2024, Laragon's maintainer
[introduced paid licences](https://github.com/leokhoa/laragon/discussions/960). Today, unlicensed use is allowed
for non-commercial purposes, with a reminder at startup and no automatic updates. Commercial use, which includes
freelance and agency work, costs $49 a year or $149 lifetime for one device.

XAMPP is free and open source for any use. So is kiln, under the Apache 2.0 licence: you can use it at work,
read the code, and change it.

## Setting up a new project

**Laragon:** create a folder in `www`, and Laragon adds `name.test` to your hosts file and creates the virtual
host. Its quick-app menu can also create a Laravel or WordPress project for you.

**XAMPP:** copy the project to `htdocs` and open `localhost/name`. For a real name, add a block to
`httpd-vhosts.conf`, add a line to the hosts file as administrator, and restart Apache.

**kiln:** create or copy a folder in `www` (or add one from anywhere), and it answers at `name.test` and
`https://name.test` within seconds. No hosts file is touched: kiln answers `*.test` lookups itself, so subdomains
like `api.name.test` work too.

## PHP versions

**Laragon** keeps extra PHP versions in its `bin\php` folder and switches between them from the menu
([its docs](https://laragon.org/docs/multi-version)). Profiles save a whole stack (PHP and MySQL versions) to
switch to for a given project.

**XAMPP** ships one PHP per download. A second version means a second XAMPP install, or swapping folders by hand.

**kiln** runs each installed PHP version at the same time, and each site uses the version you picked for it. A
legacy project on 8.1 and a new one on 8.5 run side by side, and `php -v` in each project's folder shows that
project's version, because kiln's `php` and `composer` follow the site you're in.

## HTTPS

**Laragon** can make a site's certificate trusted from its menu.

**XAMPP** comes with a self-signed certificate that browsers warn about. Trusted certificates per site are up to
you.

**kiln** has one switch. Every site then also answers at `https://` with a certificate Windows trusts. The
certificate authority behind it can only sign local names, never real websites, and it's deleted when you turn
HTTPS off.

## Apache vs nginx

If your project depends on `.htaccess` files, this matters. XAMPP is Apache only, so `.htaccess` works as it does
on most shared hosting. Laragon lets you choose Apache or nginx. kiln is nginx only: Laravel, Symfony and WordPress
work unchanged because requests fall back to `index.php`, but custom Apache rewrite rules have to be converted.

## Which should you choose?

- **Pick XAMPP** if you're learning, need the same tool on macOS or Linux, or need Apache's `.htaccess`
  behaviour.
- **Pick Laragon** if you like its menus and quick-app features and either use it non-commercially or are happy to
  pay for a licence.
- **Pick kiln** if you want automatic `.test` sites and HTTPS like Laragon, a different PHP version per project,
  a terminal that matches each site, and a free, open-source licence.

All three can be installed at once while you compare. kiln picks other ports if 80 and 3306 are already taken.
For more options, including Laravel Herd and DDEV, see [Laragon alternatives](/blog/laragon-alternatives) and
[XAMPP alternatives](/blog/xampp-alternatives).

## Frequently asked questions

### Is Laragon better than XAMPP?

For most Windows PHP developers, Laragon is more convenient: automatic .test sites, quick PHP switching and
built-in HTTPS. XAMPP is simpler, cross-platform and free for any use, while Laragon now needs a paid licence for
commercial work.

### Is Laragon faster than XAMPP?

Both run the same kind of servers (Apache or nginx, PHP, MySQL or MariaDB) on your own PC, so page speed is
similar. The difference is setup time: Laragon creates sites automatically, XAMPP needs manual virtual hosts.

### Can I use Laragon for commercial projects for free?

No. According to Laragon's pricing page, commercial use, including freelance and agency work, needs a licence
from $49 a year or $149 lifetime. Free alternatives for commercial work include kiln, XAMPP and WampServer.

### Which is better for Laravel, Laragon or XAMPP?

Laragon, because each project gets its own .test address and its terminal is set up for Composer and artisan.
kiln goes further by giving each Laravel project its own PHP version and making php in any terminal follow the
project you are in.
