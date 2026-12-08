<#
.SYNOPSIS
  Packages the website for shared hosting: ..\dist\website.zip, ready to upload
  and extract (see ..\docs\WEBSITE.md).

.DESCRIPTION
  - Copies ..\CHANGELOG.md into resources\markdown\.
  - Copies ..\dist\release\latest.json into public\ once its download URL is live
    on GitHub Releases, so the site never links to a release that isn't there.
  - Installs production dependencies (no dev packages) into a staging folder,
    because shared hosting usually has no Composer.
  - Uses .env.production as the server's .env, creating it with a fresh APP_KEY
    the first time. It is gitignored: keep it, the key must stay the same.

  Layouts:
  - public_html (default): for hosts whose web root is a fixed public_html folder
    (holostack.in: domains/kiln.holostack.in/public_html). The zip holds
    kiln\ (the app, outside the web root) and public_html\ (Laravel's public
    files, with an index.php that loads ..\kiln). Extract it in the folder
    that contains public_html.
  - public: the plain Laravel tree, for hosts that can point the web root at public\.

.EXAMPLE
  .\deploy.ps1
.EXAMPLE
  .\deploy.ps1 -Layout public
#>
param(
    [string]$Out = "..\dist\website.zip",
    [ValidateSet('public_html', 'public')][string]$Layout = 'public_html',
    [string]$AppFolder = 'kiln'
)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

New-Item -ItemType Directory -Force resources\markdown | Out-Null
Copy-Item ..\CHANGELOG.md resources\markdown\CHANGELOG.md -Force

# Extracting the zip overwrites the server's latest.json, so ship the newest
# signed feed there is: the one attached to the newest GitHub release, or the
# local build's when it is newer (a release published from this machine).
$candidates = @()
$fromGitHub = Join-Path ([IO.Path]::GetTempPath()) "kiln-deploy-feed"
Remove-Item $fromGitHub -Recurse -Force -ErrorAction SilentlyContinue
cmd /c "gh release download --repo harsha2805/kiln --pattern latest.json --dir `"$fromGitHub`" 2>nul"
if (Test-Path "$fromGitHub\latest.json") { $candidates += "$fromGitHub\latest.json" }
if (Test-Path "..\dist\release\latest.json") { $candidates += "..\dist\release\latest.json" }
$feed = $candidates | Sort-Object { [version](Get-Content $_ -Raw | ConvertFrom-Json).version } -Descending | Select-Object -First 1
if ($feed) {
    $url = (Get-Content $feed -Raw | ConvertFrom-Json).url
    try {
        Invoke-WebRequest $url -Method Head -UseBasicParsing -MaximumRedirection 5 | Out-Null
        Copy-Item $feed public\latest.json -Force
        Write-Host "latest.json: $url is live, included." -ForegroundColor Green
    } catch {
        Write-Warning "latest.json not included: $url isn't reachable yet. Publish the GitHub release first (..\publish-release.ps1)."
        # An old copy from an earlier deploy must not ship and replace the server's newer feed.
        Remove-Item public\latest.json -ErrorAction SilentlyContinue
    }
} else {
    Remove-Item public\latest.json -ErrorAction SilentlyContinue
    Write-Warning "No signed latest.json on GitHub or in ..\dist\release; the site shows 'coming soon' until a release is published."
}
Remove-Item $fromGitHub -Recurse -Force -ErrorAction SilentlyContinue

if (-not (Test-Path .env.production)) {
    $key = (php artisan key:generate --show).Trim()
    (Get-Content .env.example) `
        -replace '^APP_ENV=.*', 'APP_ENV=production' `
        -replace '^APP_DEBUG=.*', 'APP_DEBUG=false' `
        -replace '^APP_KEY=.*', "APP_KEY=$key" `
        -replace '^LOG_LEVEL=.*', 'LOG_LEVEL=error' |
        Set-Content .env.production -Encoding ascii
    Write-Host "Created .env.production with a new APP_KEY. Keep this file; it isn't in git." -ForegroundColor Yellow
}

$root = Join-Path ([IO.Path]::GetTempPath()) "kiln-website-$([guid]::NewGuid().ToString('n'))"
$stage = Join-Path $root $AppFolder
New-Item -ItemType Directory $stage | Out-Null
try {
    # robocopy exit codes below 8 mean success.
    # Only what the server runs: no tests, editor or git files, docs, or the
    # database folder (the site has no database). The storage folders' .gitignore
    # placeholders stay out too: public_html\index.php makes those folders.
    robocopy . $stage /E /NFL /NDL /NJH /NJS /NP `
        /XD vendor node_modules tests database .git .idea .vscode `
        /XF .env .env.* *.log database.sqlite .phpunit.result.cache deploy.ps1 `
            .editorconfig .gitattributes .gitignore .npmrc AGENTS.md CLAUDE.md README.md phpunit.xml | Out-Null
    if ($LASTEXITCODE -ge 8) { throw "robocopy failed ($LASTEXITCODE)" }
    # This machine's caches list dev packages; composer writes fresh ones below.
    Get-ChildItem (Join-Path $stage "bootstrap\cache") -File -Filter *.php -ErrorAction SilentlyContinue | Remove-Item
    Copy-Item .env.production (Join-Path $stage .env)
    foreach ($d in "storage\framework\cache\data", "storage\framework\sessions", "storage\framework\views", "storage\logs") {
        Get-ChildItem (Join-Path $stage $d) -File -ErrorAction SilentlyContinue | Where-Object Name -ne .gitignore | Remove-Item
    }
    # Cache entries sit two folders down; this machine's would replace the server's.
    Get-ChildItem (Join-Path $stage "storage\framework\cache\data") -Directory -ErrorAction SilentlyContinue | Remove-Item -Recurse -Force
    # Composer reports progress on stderr, which Windows PowerShell turns into an
    # error under 'Stop'; merge it inside cmd and judge by the exit code.
    cmd /c "composer install --no-dev --optimize-autoloader --no-interaction --no-progress --working-dir `"$stage`" 2>&1" | Select-Object -Last 2
    if ($LASTEXITCODE) { throw "composer install failed" }
    # composer.lock and artisan were needed for the install only. composer.json
    # stays: Laravel reads the app's namespace from it.
    Remove-Item (Join-Path $stage composer.lock), (Join-Path $stage artisan)

    $packed = $stage
    if ($Layout -eq 'public_html') {
        # public\ becomes the host's web root; its index.php loads the app from
        # the sibling folder and tells Laravel where its public files now are.
        Move-Item (Join-Path $stage public) (Join-Path $root public_html)
        @'
<?php

// Generated by deploy.ps1 for hosts whose web root is public_html: the app
// lives in ../APPDIR, outside the web root.

use Illuminate\Foundation\Application;
use Illuminate\Http\Request;

define('LARAVEL_START', microtime(true));

if (file_exists($maintenance = __DIR__.'/../APPDIR/storage/framework/maintenance.php')) {
    require $maintenance;
}

// The zip carries no empty folders (a zip made on Windows can't give them Unix
// permissions, and panels extract them as drw-r--r--, which PHP can't enter),
// so make the ones Laravel writes to, or repair them.
foreach (['app/public', 'framework/cache/data', 'framework/sessions', 'framework/views', 'logs'] as $dir) {
    $path = __DIR__.'/../APPDIR/storage/'.$dir;
    if (!is_dir($path)) {
        @mkdir($path, 0755, true);
    } elseif (!is_writable($path) || !is_executable($path)) {
        @chmod($path, 0755);
    }
}

require __DIR__.'/../APPDIR/vendor/autoload.php';

/** @var Application $app */
$app = require_once __DIR__.'/../APPDIR/bootstrap/app.php';
$app->usePublicPath(__DIR__);
$app->handleRequest(Request::capture());
'@.Replace('APPDIR', $AppFolder) | Set-Content (Join-Path $root 'public_html\index.php') -Encoding ascii
        $packed = $root
    }

    $zip = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot $Out))
    New-Item -ItemType Directory -Force (Split-Path $zip) | Out-Null
    if (Test-Path $zip) { Remove-Item $zip }
    # Not Compress-Archive: Windows PowerShell writes "public\index.php", which a
    # Linux host's unzip extracts as one oddly named file instead of folders.
    Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem
    $archive = [IO.Compression.ZipFile]::Open($zip, 'Create')
    try {
        $base = (Resolve-Path $packed).Path.TrimEnd('\') + '\'
        foreach ($file in Get-ChildItem $packed -Recurse -File -Force) {
            $name = $file.FullName.Substring($base.Length).Replace('\', '/')
            [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive, $file.FullName, $name, 'Optimal') | Out-Null
        }
        # No entries for empty folders: public_html\index.php creates the storage
        # folders on the server with proper permissions.
    } finally { $archive.Dispose() }
    Write-Host ("{0} ({1:N1} MB, {2} layout). Upload and extract it as described in docs\WEBSITE.md." -f $zip, ((Get-Item $zip).Length / 1MB), $Layout) -ForegroundColor Green
} finally {
    Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
}
