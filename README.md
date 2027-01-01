<p align="center">
  <a href="https://kiln.holostack.in">
    <img src="assets/icon.png" width="96" height="96" alt="kiln logo">
  </a>
</p>

<h1 align="center">kiln</h1>

<p align="center">
  <b>Every project folder, served.</b><br>
  A local PHP stack for Windows: nginx, PHP 8.1–8.6 per site, MySQL and Mailpit, run from one small app.
</p>

<p align="center">
  <a href="https://github.com/harsha2805/kiln/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/harsha2805/kiln?style=flat-square&label=release&color=FF7A1A"></a>
  <a href="https://github.com/harsha2805/kiln/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/harsha2805/kiln/total?style=flat-square&color=24272B"></a>
  <a href="LICENSE"><img alt="License: Apache 2.0" src="https://img.shields.io/badge/license-Apache%202.0-2E7D32?style=flat-square"></a>
  <img alt="Windows 10 and 11" src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4?style=flat-square">
</p>

<p align="center">
  <a href="https://kiln.holostack.in/download"><b>Download for Windows</b></a> ·
  <a href="https://kiln.holostack.in">Website</a> ·
  <a href="docs/GUIDE.md">Guide</a> ·
  <a href="https://kiln.holostack.in/blog">Blog</a> ·
  <a href="https://kiln.holostack.in/changelog">Changelog</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/dashboard-dark.png">
    <img src="assets/dashboard-light.png" width="820" alt="The kiln window: servers running, five sites with their .test addresses and PHP versions, and one site's details">
  </picture>
</p>

## Features

- **Drop a folder, get a site.** Every folder in `www` is live at `name.test` within seconds, subdomains included.
  Projects elsewhere join with **Add folder**; no hosts file or vhost to write.
- **PHP per site.** PHP 8.1 to 8.6 side by side, one picked per site. In any terminal, `php` and `composer` follow
  the site you're in.
- **Node.js per site.** Node.js 18 to 26 with npm. `node`, `npm` and `npx` follow the site's `.nvmrc`,
  `package.json` or the version you pick.
- **New sites and imports.** Laravel, WordPress, Symfony or plain PHP with its own database in one step; bring
  Laragon's, XAMPP's or WampServer's projects and databases over.
- **Trusted HTTPS** from a local certificate authority Windows trusts, limited to local names. No admin rights.
- **MySQL, phpMyAdmin, Mailpit, Xdebug** and Microsoft's SQL Server extensions, each one switch away.
- **AI guide** that tells Claude Code, Codex, Cursor and Copilot how each site runs on this machine.
- **Verified and private.** Servers come from their publishers, checked against pinned SHA-256 hashes. Signed
  updates, no telemetry.

## Install

**Installer:** download it from [kiln.holostack.in](https://kiln.holostack.in) and run it. It installs for your
account (no admin prompt), and the first launch downloads the PHP and MySQL versions you pick.

**winget:**

```powershell
winget install HoloStack.kiln
```

**Chocolatey**, in an administrator terminal:

```powershell
choco install kiln
```

**Scoop:**

```powershell
scoop bucket add kiln https://github.com/harsha2805/kiln
scoop install kiln
```

**Portable:** the [zip](https://kiln.holostack.in/download/portable) runs from any folder.

> [!NOTE]
> kiln isn't code-signed yet, so Windows may show "Windows protected your PC" the first time: choose **More info →
> Run anyway**. Every release is built by [GitHub Actions](.github/workflows/release.yml) from a tagged commit, with
> its hashes in `SHA256SUMS.txt`.

## Quick start

```powershell
kiln init                            # download nginx, PHP and MySQL, pick free ports
kiln up                              # start everything
kiln new shop --template laravel     # a Laravel site with its own database, at shop.test
kiln pkg install php 8.6             # add a PHP version
kiln dns on; kiln https on           # .test addresses and trusted HTTPS
kiln doctor                          # check the setup
```

Or do all of it from the app in the tray. The [guide](docs/GUIDE.md) covers every page and command.

## Build from source

Needs Go 1.27+: `.\build.ps1 -Version 0.1.0` builds `dist\kiln.exe`, `dist\kiln-app.exe` and the shims;
`go test ./...` runs the tests. Releases: [docs/RELEASING.md](docs/RELEASING.md).

## Privacy

No telemetry. kiln goes online only to check for updates once a day (it can be turned off), to download an update
you choose, and to download servers from their publishers when you install them.
[Details](https://kiln.holostack.in/privacy).

## License

[Apache 2.0](LICENSE), by Harsha ([HoloStack](https://holostack.in)). Keep the [NOTICE](NOTICE) file if you
redistribute it, and give a fork its own name. nginx, PHP, MySQL, phpMyAdmin, Mailpit, Node.js and Composer are downloaded
from their publishers at run time, under their own licenses; none are bundled.

<p align="center">
  <sub><a href="https://github.com/sponsors/harsha2805">Sponsor the work ❤️</a></sub>
</p>
