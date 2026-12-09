**In short:** unzip each PHP version (Non Thread Safe builds from windows.php.net) into its own folder, run one
`php-cgi.exe` per version on its own port, point each site's nginx config at the right port, and put the right
version first on `PATH` in the terminal. Or let a tool do it: in kiln you pick the version per site from a
dropdown, and `php` in the terminal follows automatically.

Sooner or later every PHP developer on Windows has two projects that need different PHP versions: a client site
stuck on PHP 8.1 and a new Laravel app that wants 8.4 or later. This guide shows how to run several PHP versions
side by side, so each project gets its own version both in the browser and in the terminal. First the manual
way, so you understand what's happening, then the quick way.

> **Disclosure:** the quick way uses kiln, which I make. The manual way works with no extra tools at all.

## How it works

Two facts make multiple versions possible:

1. **PHP for Windows is just a folder.** The builds on [windows.php.net](https://windows.php.net/download/) are
   zip files. Unzip 8.2 into one folder and 8.4 into another, and neither knows the other exists.
2. **A web server can send each site to a different PHP.** With nginx (or Apache's `mod_fcgid`), PHP runs as a
   separate FastCGI process. Start one `php-cgi.exe` per version on its own port, and point each site at the port
   of the version it needs.

The terminal is the part people forget. The `php` you type runs whichever `php.exe` comes first on your `PATH`, so
it has to follow the project too, or `composer install` and `php artisan` run on the wrong version.

## The manual way

### 1. Download the PHP builds

From [windows.php.net](https://windows.php.net/download/), download the **x64 Non Thread Safe** zip of each
version you need (Non Thread Safe is the build for FastCGI; Thread Safe is for Apache's `mod_php`). Unzip them
into folders named by version:

```text
C:\php\8.2\php.exe
C:\php\8.4\php.exe
```

PHP 8 needs the [Microsoft Visual C++ 2015-2022 redistributable (x64)](https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist).
If `php -v` fails with a missing `VCRUNTIME140.dll`, that's why.

### 2. Give each version its own php.ini

In each folder, copy `php.ini-development` to `php.ini` and turn on the extensions your projects need (`curl`,
`mbstring`, `openssl`, `pdo_mysql`, `fileinfo`, `zip`...). Set `extension_dir = "ext"` so each version loads its
own extensions, never the other's.

### 3. Start one php-cgi per version

Each version listens on its own port:

```powershell
$env:PHP_FCGI_MAX_REQUESTS = 0   # otherwise php-cgi quits after 500 requests
Start-Process C:\php\8.2\php-cgi.exe -ArgumentList '-b', '127.0.0.1:9082' -WindowStyle Hidden
Start-Process C:\php\8.4\php-cgi.exe -ArgumentList '-b', '127.0.0.1:9084' -WindowStyle Hidden
```

The `PHP_FCGI_MAX_REQUESTS` line matters: by default `php-cgi.exe` exits after 500 requests, and on Windows
nothing restarts it. Your site then fails with "502 Bad Gateway" until you start it again.

### 4. Point each site at its version

In nginx, each site's `server` block passes PHP requests to the right port:

```nginx
server {
    listen      80;
    server_name legacy.test;
    root        C:/sites/legacy/public;
    index       index.php;

    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }

    location ~ \.php$ {
        fastcgi_pass  127.0.0.1:9082;   # PHP 8.2
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        include       fastcgi_params;
    }
}
```

Copy the block for the next site with `fastcgi_pass 127.0.0.1:9084;` for PHP 8.4. Then add each name to
`C:\Windows\System32\drivers\etc\hosts` (as administrator):

```text
127.0.0.1  legacy.test
127.0.0.1  newapp.test
```

### 5. Make the terminal match

The simplest approach is a short function per version in your PowerShell profile (`notepad $PROFILE`):

```powershell
function php82 { & C:\php\8.2\php.exe @args }
function php84 { & C:\php\8.4\php.exe @args }
function use-php($v) { $env:Path = "C:\php\$v;" + $env:Path; php -v }
```

`use-php 8.2` puts 8.2 first for that terminal window only. Composer then uses it too. You can also pin a
project's PHP for Composer, so it never installs packages the server can't run:

```powershell
composer config platform.php 8.2.0
```

### What the manual way costs you

It works, and it's worth doing once to understand it. But you now maintain: a `php.ini` per version, a php-cgi
process per version that has to start with Windows, an nginx block and a hosts entry per site, and the
discipline to run `use-php` before every `composer` command. And when you upgrade 8.2.x to the next patch release,
you update the paths everywhere.

## The quick way: kiln

[kiln](/) does all of the above for you, and keeps it in sync.

1. **Install kiln** and let it set up. It downloads nginx, PHP and MySQL from their publishers and checks each
   download against a pinned SHA-256 hash.
2. **Install more PHP versions** from the PHP page, or from a terminal:

   ```powershell
   kiln pkg install php 8.2
   kiln pkg install php 8.5
   ```

3. **Pick a version per site.** Every folder in `www` is a site at `name.test`. Choose its PHP version from the
   dropdown in the Sites list. kiln starts one php-cgi pool per version, writes the nginx config, and restarts
   whatever needs it.
4. **Use the terminal as normal.** kiln's `php` and `composer` follow the site you're in:

   ```powershell
   cd D:\kiln\www\legacy; php -v       # PHP 8.2
   cd ..\newapp; composer install      # runs on PHP 8.5
   $env:KILN_PHP = "8.4"; php -v       # force a version for this terminal
   ```

Each version keeps its own `php.ini`, which you can edit in a settings form (with extension switches) or as text.
Change a site's version in the app and the terminal follows straight away.

## Other tools that do this

- **[Laravel Herd](https://herd.laravel.com/)** can pin a PHP version per site (it calls this isolation). Free
  for PHP itself; databases need Herd Pro.
- **WampServer** can give a virtual host its own PHP version when PHP runs as FCGI.
- **Laragon** switches PHP from its menu, and its profiles switch the whole stack per project.
- **[DDEV](https://ddev.com/)** sets the PHP version per project in a config file, inside Docker containers.

See [Laragon alternatives](/blog/laragon-alternatives) and [XAMPP alternatives](/blog/xampp-alternatives) for a
fuller comparison.

## Common problems

**"The site shows one version, `php -v` shows another."** Your terminal is finding a different `php.exe` first on
`PATH`. Run `where.exe php` to list every `php.exe` in PATH order; the first one wins.

**"Extensions are missing on one version."** Each version has its own `php.ini` and `ext` folder. Turn the
extension on in that version's `php.ini`, then restart its php-cgi.

**"502 Bad Gateway after a while."** php-cgi exited after its request limit, or crashed. Set
`PHP_FCGI_MAX_REQUESTS=0` before starting it, or use a tool that restarts it (kiln does).

**"Composer installs packages that need a newer PHP."** Run Composer with the project's PHP, and pin it with
`composer config platform.php`.

## Frequently asked questions

### Can I install two versions of PHP on Windows?

Yes. PHP for Windows is a zip file, so each version can live in its own folder, such as C:\php\8.2 and
C:\php\8.4. They don't interfere with each other; what matters is which one your web server and your terminal
use.

### How do I switch the PHP version in the Windows command line?

Put the version's folder first on PATH for that terminal, for example with
$env:Path = "C:\php\8.2;" + $env:Path in PowerShell, then check with php -v. Tools like kiln do this per project
automatically.

### Should I use Thread Safe or Non Thread Safe PHP on Windows?

Non Thread Safe (NTS) for nginx, IIS or any FastCGI setup, which is what you need to run several versions at once.
Thread Safe (TS) is for Apache's mod_php.

### How do I check which PHP version a site is using?

Put a file containing `<?php phpinfo();` in the site's folder and open it in the browser, then compare with
`php -v` in the project's folder. If they differ, your terminal is using a different `php.exe`; `where.exe php`
lists them in PATH order.
