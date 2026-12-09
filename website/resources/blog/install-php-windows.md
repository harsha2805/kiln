**In short:** download the **x64 Non Thread Safe** zip from [windows.php.net](https://windows.php.net/download/),
unzip it to `C:\php`, install the Microsoft Visual C++ redistributable, copy `php.ini-development` to `php.ini`
and turn on the extensions you need, then add `C:\php` to your `PATH`. Check it with `php -v`. Add Composer with
its Windows installer. If you also want a web server, database and `.test` addresses, a stack like kiln installs
all of it at once.

> **Disclosure:** I make kiln, mentioned at the end. The steps before it need nothing but PHP.

## 1. Download the right build

Go to [windows.php.net/download](https://windows.php.net/download/). Each PHP version has several zips. Pick:

- **The newest version** your projects support.
- **x64**, for 64-bit Windows 10 and 11.
- **Non Thread Safe (NTS)** for the command line, Composer, the built-in server and nginx. Choose **Thread Safe**
  only if you'll load PHP into Apache as a module.

## 2. Unzip it

Extract the zip to a short path without spaces, such as `C:\php`. Inside you'll find `php.exe`, `php-cgi.exe`, an
`ext` folder and two sample ini files. (If you plan to run several versions later, use `C:\php\8.4` and so on;
see [running multiple PHP versions](/blog/multiple-php-versions-windows).)

## 3. Install the Visual C++ runtime

PHP for Windows is built with Visual Studio and needs Microsoft's
[Visual C++ 2015-2022 redistributable (x64)](https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist).
Many PCs already have it. If `php -v` later fails with "VCRUNTIME140.dll was not found", this is the fix.

## 4. Create php.ini and turn on extensions

In `C:\php`, copy `php.ini-development` to `php.ini` and open it in a text editor. Then:

1. Find `;extension_dir = "ext"` and remove the `;`, so PHP finds its extensions folder.
2. Remove the `;` in front of the extensions most projects need:

   ```ini
   extension=curl
   extension=fileinfo
   extension=mbstring
   extension=openssl
   extension=pdo_mysql
   extension=pdo_sqlite
   extension=zip
   ```

3. Optionally set your time zone, for example `date.timezone = Asia/Kolkata` or `Europe/London`.

## 5. Add PHP to PATH

So that `php` works in any terminal:

1. Press **Start**, type **environment**, and open **Edit environment variables for your account**.
2. Select **Path**, click **Edit**, then **New**, and enter `C:\php`.
3. Click **OK**, then open a **new** terminal (open ones keep the old PATH).

Check it:

```powershell
php -v        # shows the version
php -m        # lists loaded extensions
php --ini     # shows which php.ini was loaded
```

If `php --ini` says "Loaded Configuration File: (none)", PHP didn't find your `php.ini`: check it's named exactly
`php.ini` (not `php.ini.txt`) and sits next to `php.exe`.

## 6. Install Composer

Download and run **Composer-Setup.exe** from [getcomposer.org](https://getcomposer.org/download/). It asks for your
`php.exe`, checks your setup and adds `composer` to PATH. Then, in a new terminal:

```powershell
composer --version
```

## 7. Run something

PHP has a built-in web server for development. In any folder with an `index.php`:

```powershell
php -S localhost:8000
```

Open `http://localhost:8000`. For Laravel, `php artisan serve` does the same.

## Quicker routes

- **php.new**, from the Laravel team, installs PHP, Composer and the Laravel installer with one PowerShell command
  (see [Laravel's installation guide](https://laravel.com/docs/installation)).
- **Package managers** such as Scoop and Chocolatey have PHP packages, handy if you already use them.

## When you need more than PHP

The built-in server runs one project at a time, with no database, no HTTPS and one PHP version. Once you have real
projects, a local stack saves the setup. kiln downloads PHP (8.1 to 8.5, side by side), nginx and MySQL from their
publishers, verifies each download, serves every folder in `www` at `name.test`, and makes `php` and `composer` in
any terminal follow the project you're in. It's free and installs without an admin prompt. See
[the best local PHP environments for Windows](/blog/best-local-php-development-environment-windows) for the other
options.

## Frequently asked questions

### Which PHP download should I choose for Windows?

The x64 Non Thread Safe (NTS) zip of the newest version your projects support. Choose Thread Safe only if you'll
run PHP as an Apache module.

### How do I fix "VCRUNTIME140.dll was not found" when running PHP?

Install Microsoft's Visual C++ 2015-2022 redistributable (x64), then open a new terminal and run php -v again.

### Why are PHP extensions not loading on Windows?

Usually because php.ini wasn't found or extension_dir isn't set. Run php --ini to see which file was loaded, make
sure extension_dir = "ext" is uncommented, and remove the ; in front of each extension line.

### How do I check if PHP is installed on Windows?

Open a terminal and run php -v. If Windows says php isn't recognised, PHP's folder isn't on your PATH yet, or the
terminal was open before you changed PATH.

### Do I need XAMPP to run PHP on Windows?

No. PHP runs on its own: unzip it, add it to PATH, and use php -S for a development server. Bundles like XAMPP or
kiln add a web server, database and site addresses on top.
