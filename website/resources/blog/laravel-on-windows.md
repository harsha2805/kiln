> **Disclosure:** I make kiln, one of the options below. Facts about the others were checked on December 8, 2026,
> including [Laravel's installation guide](https://laravel.com/docs/installation).

**In short:** you don't need Docker to build Laravel apps on Windows. For one project, Laravel's own **php.new**
script installs PHP and Composer, and `composer run dev` serves the app. For several projects, use a local stack
that gives each one a `.test` address: **Laravel Herd** (official, databases in the paid Pro version) or **kiln**
(free, MySQL included, a PHP version per project). Choose **Sail with WSL2** if your team standardises on Docker.

## Option 1: php.new and the built-in server (one project)

Laravel's installation guide recommends [php.new](https://php.new) for Windows: a PowerShell one-liner, run as
administrator, that installs PHP, Composer and the Laravel installer. Then:

```powershell
laravel new shop
cd shop
npm install             # front-end packages; needs Node.js
composer run dev        # starts the dev server and Vite together
```

The app runs at `http://localhost:8000`.

**Good:** official, quick, nothing else to learn.
**Limits:** one global PHP version for every project, an address that changes with the port, no HTTPS, no
database server (new Laravel apps use SQLite by default, which is fine to start with), and **Node.js** is a
separate install (Herd includes it, and Sail runs it inside Docker).

## Option 2: Laravel Herd

[Herd](https://herd.laravel.com/) is the Laravel team's desktop app, and the other option the installation guide
mentions. It serves every project in `%USERPROFILE%\Herd` at `name.test`, with nginx, several PHP versions (pin one
per site), Node.js and HTTPS, for free.

MySQL, PostgreSQL, Redis, the mail catcher and the debugging tools are in **Herd Pro**, at $99 a year; Laravel's
guide points free users at DBngin for databases. Herd's setup on Windows needs administrator rights.

**Good:** polished, made for Laravel, Forge integration.
**Limits:** databases and mail cost money; Laravel-centred.

## Option 3: kiln

kiln is a free, open-source stack for Windows with nginx, PHP 8.1 to 8.5 and MySQL. For Laravel it works like
this:

1. **Install kiln** and let its first launch download PHP and MySQL. It installs for your account, no admin prompt.
2. **Create the project inside `www`:**

   ```powershell
   cd C:\kiln\www
   composer create-project laravel/laravel shop
   ```

   kiln notices the new folder once Composer has finished, finds Laravel's `public/` folder on its own, and serves
   it at `http://shop.test` (and `https://shop.test` once HTTPS is on). An existing project works the same: clone
   it into `www`, or use **Add folder** where it already is.
3. **Pick the PHP version** the project needs from the Sites list.
4. **Use MySQL if you want it.** Create the database in phpMyAdmin (it opens already logged in), then set these in
   `.env` with the login from the Database page (`kiln db creds` in a terminal). The site's details panel can also
   give the site a MySQL user of its own.

   ```ini
   DB_CONNECTION=mysql
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_DATABASE=shop
   DB_USERNAME=root
   DB_PASSWORD=...
   ```

5. **Catch mail with Mailpit.** The site's details can point `.env` at it, or set `MAIL_MAILER=smtp`,
   `MAIL_HOST=127.0.0.1`, `MAIL_PORT=1025`. Messages appear in the app and at `http://127.0.0.1:8025`, and never
   reach real inboxes.
6. **Run artisan as usual.** `php` and `composer` in any terminal use the project's PHP version and its `php.ini`:
   `php artisan migrate` runs on the same PHP the site is served with.

What kiln doesn't do for Laravel: it doesn't include **Node.js** (install it from nodejs.org, or with a version
manager, for `npm run dev`), **Redis** or **PostgreSQL**. Don't run `php artisan serve` for a kiln site: nginx is
already serving it. kiln's AI guide tells coding agents exactly that, along with the site's URL, PHP and database.

**Good:** free for any use, MySQL and mail included, a PHP version per project, terminal matches the site.
**Limits:** Windows only, nginx only, no Redis or PostgreSQL yet.

## Option 4: Laravel Sail with WSL2 and Docker

[Laravel Sail](https://laravel.com/docs/sail) runs your app in Docker containers with the exact services you
choose: MySQL, PostgreSQL, Redis, Meilisearch and more. On Windows that means Docker Desktop with WSL2, and your
code should live inside the Linux file system for good performance.

**Good:** matches production closely, any service, same setup for the whole team.
**Limits:** heavier, needs Docker (Docker Desktop requires a paid subscription at larger companies), and slow if
the code sits on a Windows drive.

## Which one to pick

| Situation | Pick |
|---|---|
| Learning Laravel, one project | php.new + `composer run dev` |
| Several projects, want everything free | kiln |
| Laravel-only work, company pays for tools | Herd Pro |
| Team needs Redis/PostgreSQL and identical environments | Sail (or DDEV) |

## Frequently asked questions

### Do I need Docker to run Laravel on Windows?

No. Laravel runs on Windows builds of PHP. php.new, Laravel Herd and kiln all run Laravel natively; Docker (through
Laravel Sail) is optional, for teams that want containers.

### What is the best way to run Laravel on Windows?

For one project, php.new and composer run dev. For several projects, a stack with .test addresses and a PHP
version per project: Laravel Herd (databases in Pro) or kiln (free, MySQL included).

### Is Laravel Herd free on Windows?

The core is free: PHP, nginx, Node.js and .test sites. MySQL, PostgreSQL, Redis, mail and debugging tools need
Herd Pro, which costs $99 a year.

### Why does php artisan use a different PHP version than my site?

Your terminal runs the first php.exe on PATH, which may not be the one serving the site. Run where.exe php to see
them in order. kiln avoids this by making php in a terminal follow the project you're in.

### Can I use MySQL with Laravel on Windows for free?

Yes. kiln includes MySQL with phpMyAdmin for free, and XAMPP and WampServer include MariaDB or MySQL. With Herd,
MySQL is part of Pro, or you can install a database separately.
