<#
.SYNOPSIS
  Writes the package-manager manifests for a published kiln release.

.DESCRIPTION
  Run after publish-release.ps1, once the release is on GitHub:

    .\update-packages.ps1 -Version 2.2.4

  It downloads the release's SHA256SUMS.txt (the published files, not a local
  build) and rewrites:

    bucket\kiln.json                       Scoop: scoop bucket add kiln https://github.com/harsha2805/kiln
    packaging\winget\<version>\*.yaml      winget: the three manifests to submit to microsoft/winget-pkgs
    packaging\chocolatey\kiln.nuspec       Chocolatey: the package to `choco pack` and `choco push`
    packaging\chocolatey\tools\*.ps1

  Then commit and push them. Scoop users get the update from the bucket at
  once; winget (submit-winget.ps1) and Chocolatey need them submitted (see
  docs\RELEASING.md, "Package managers").
#>
param([Parameter(Mandatory)][string]$Version)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw "Version must look like 1.2.3" }

$repo = 'harsha2805/kiln'
$tag = "v$Version"
$base = "https://github.com/$repo/releases/download/$tag"
$setup = "kiln_setup_$Version.exe"
$zip = "kiln_${Version}_portable.zip"

# The published checksums, from the release itself.
$tmp = Join-Path ([IO.Path]::GetTempPath()) "kiln-packages-$Version"
New-Item -ItemType Directory -Force $tmp | Out-Null
cmd /c "gh release download $tag --repo $repo --pattern SHA256SUMS.txt --dir `"$tmp`" --clobber 2>&1"
if ($LASTEXITCODE) { throw "Couldn't download SHA256SUMS.txt for $tag. Is it published?" }
$sums = @{}
foreach ($line in Get-Content (Join-Path $tmp 'SHA256SUMS.txt')) {
    if ($line -match '^([0-9a-fA-F]{64})\s+\*?(\S+)$') { $sums[$Matches[2]] = $Matches[1].ToUpper() }
}
if (-not $sums[$setup] -or -not $sums[$zip]) { throw "SHA256SUMS.txt for $tag lacks $setup or $zip" }
$published = (cmd /c "gh release view $tag --repo $repo --json publishedAt --jq .publishedAt") | Out-String
$date = ([datetime]$published.Trim()).ToString('yyyy-MM-dd')

$utf8 = New-Object System.Text.UTF8Encoding $false
function Write-Text([string]$path, [string]$text) {
    New-Item -ItemType Directory -Force (Split-Path $path) | Out-Null
    [IO.File]::WriteAllText((Join-Path $PSScriptRoot $path), ($text -replace "`r`n", "`n"), $utf8)
    Write-Host "  wrote $path"
}

$short = 'Local PHP development stack for Windows: nginx, a PHP version per site, MySQL and Mailpit, run from one small app.'

# ---- Scoop ----------------------------------------------------------------
# The portable zip. The stack folder (servers, sites, databases) lives
# elsewhere (C:\kiln by default), so nothing needs persisting across updates.
Write-Text 'bucket\kiln.json' @"
{
    "version": "$Version",
    "description": "$short",
    "homepage": "https://kiln.holostack.in",
    "license": "Apache-2.0",
    "notes": [
        "Open kiln from the Start menu. It sets up your stack folder (C:\\kiln by default) the first time.",
        "Quit kiln from its tray icon before 'scoop update kiln'. kiln's own update check sends portable copies to the download page."
    ],
    "architecture": {
        "64bit": {
            "url": "$base/$zip",
            "hash": "$($sums[$zip].ToLower())"
        }
    },
    "bin": "kiln.exe",
    "shortcuts": [
        [
            "kiln-app.exe",
            "kiln"
        ]
    ],
    "env_add_path": "shims",
    "checkver": {
        "github": "https://github.com/$repo"
    },
    "autoupdate": {
        "architecture": {
            "64bit": {
                "url": "https://github.com/$repo/releases/download/v`$version/kiln_`$version_portable.zip"
            }
        },
        "hash": {
            "url": "`$baseurl/SHA256SUMS.txt"
        }
    }
}

"@

# ---- winget -----------------------------------------------------------------
# The per-user Inno Setup installer. /NOLAUNCH keeps it from opening kiln.
$id = 'HoloStack.kiln'
$mv = '1.28.0'
$wdir = "packaging\winget\$Version"
Get-ChildItem packaging\winget -Directory -ErrorAction SilentlyContinue | Where-Object Name -ne $Version | Remove-Item -Recurse -Force
Write-Text "$wdir\$id.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.version.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $Version
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $mv
"@
Write-Text "$wdir\$id.installer.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.installer.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $Version
MinimumOSVersion: 10.0.0.0
InstallerType: inno
Scope: user
InstallModes:
- interactive
- silent
- silentWithProgress
InstallerSwitches:
  Custom: /NOLAUNCH
UpgradeBehavior: install
Commands:
- kiln
ReleaseDate: $date
AppsAndFeaturesEntries:
- DisplayName: kiln
  Publisher: HoloStack
  ProductCode: kiln_is1
Installers:
- Architecture: x64
  InstallerUrl: $base/$setup
  InstallerSha256: $($sums[$setup])
ManifestType: installer
ManifestVersion: $mv
"@
Write-Text "$wdir\$id.locale.en-US.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.defaultLocale.$mv.schema.json
PackageIdentifier: $id
PackageVersion: $Version
PackageLocale: en-US
Publisher: HoloStack
PublisherUrl: https://kiln.holostack.in
PublisherSupportUrl: https://github.com/$repo/issues
PrivacyUrl: https://kiln.holostack.in/privacy
Author: Harshavardhan C
PackageName: kiln
PackageUrl: https://kiln.holostack.in
License: Apache-2.0
LicenseUrl: https://github.com/$repo/blob/main/LICENSE
ShortDescription: '$short'
Description: |-
  kiln runs a local PHP development stack on Windows from one small app: nginx, official PHP builds with a
  version per site, MySQL, phpMyAdmin and Mailpit, each downloaded from its maker and checked against a pinned
  SHA-256. It makes new Laravel, WordPress or Symfony sites with their database, imports projects and databases
  from Laragon or XAMPP, gives every site a .test address and HTTPS, and switches Xdebug per PHP version. php and
  composer in a terminal use the site's own PHP version.
Moniker: kiln
Tags:
- php
- laravel
- wordpress
- nginx
- mysql
- mailpit
- local-development
- web-development
ReleaseNotesUrl: https://github.com/$repo/releases/tag/$tag
Documentations:
- DocumentLabel: README
  DocumentUrl: https://github.com/$repo#readme
ManifestType: defaultLocale
ManifestVersion: $mv
"@

# ---- Chocolatey ---------------------------------------------------------------
# Chocolatey runs Setup as administrator; the installer is per-user, so it
# installs for the account that runs choco, and /NOLAUNCH keeps kiln from
# starting elevated.
Write-Text 'packaging\chocolatey\kiln.nuspec' @"
<?xml version="1.0" encoding="utf-8"?>
<package xmlns="http://schemas.microsoft.com/packaging/2015/06/nuspec.xsd">
  <metadata>
    <id>kiln</id>
    <version>$Version</version>
    <title>kiln</title>
    <authors>HoloStack</authors>
    <owners>harsha2805</owners>
    <projectUrl>https://kiln.holostack.in</projectUrl>
    <iconUrl>https://kiln.holostack.in/img/icon.png</iconUrl>
    <licenseUrl>https://github.com/$repo/blob/main/LICENSE</licenseUrl>
    <requireLicenseAcceptance>false</requireLicenseAcceptance>
    <projectSourceUrl>https://github.com/$repo</projectSourceUrl>
    <packageSourceUrl>https://github.com/$repo/tree/main/packaging/chocolatey</packageSourceUrl>
    <docsUrl>https://github.com/$repo#readme</docsUrl>
    <bugTrackerUrl>https://github.com/$repo/issues</bugTrackerUrl>
    <tags>php laravel wordpress nginx mysql mailpit local-development web-development</tags>
    <summary>$short</summary>
    <description>kiln runs a local PHP development stack on Windows from one small app: nginx, official PHP builds with a version per site, MySQL, phpMyAdmin and Mailpit, each downloaded from its maker and checked against a pinned SHA-256. It makes new Laravel, WordPress or Symfony sites with their database, imports projects and databases from Laragon or XAMPP, gives every site a .test address and HTTPS, and switches Xdebug per PHP version.

kiln installs for the Windows account that runs choco (it is a per-user app), and its servers and sites live in a stack folder it sets up the first time you open it (C:\kiln by default). Uninstalling keeps that folder.</description>
    <releaseNotes>https://github.com/$repo/releases/tag/$tag</releaseNotes>
  </metadata>
  <files>
    <file src="tools\**" target="tools" />
  </files>
</package>
"@
Write-Text 'packaging\chocolatey\tools\chocolateyinstall.ps1' @"
`$ErrorActionPreference = 'Stop'
`$packageArgs = @{
  packageName    = `$env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = '$base/$setup'
  checksum64     = '$($sums[$setup])'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs
"@
Write-Text 'packaging\chocolatey\tools\chocolateyuninstall.ps1' @"
`$ErrorActionPreference = 'Stop'
[array]`$keys = Get-UninstallRegistryKey -SoftwareName 'kiln'
if (`$keys.Count -eq 1) {
  Uninstall-ChocolateyPackage -PackageName `$env:ChocolateyPackageName -FileType 'exe' ``
    -SilentArgs '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -File (`$keys[0].UninstallString -replace '"', '')
} elseif (`$keys.Count -eq 0) {
  Write-Warning 'kiln is already uninstalled.'
} else {
  Write-Warning "Found `$(`$keys.Count) kiln entries; uninstall kiln from Windows Settings > Apps."
}
"@

if (Get-Command winget -ErrorAction SilentlyContinue) {
    # Warnings (an older winget not knowing this schema version, as on GitHub's
    # runners) return a non-zero code too; only a failed validation stops here.
    $result = cmd /c "winget validate --manifest `"$wdir`" 2>&1" | Out-String
    Write-Host $result.Trim()
    if ($result -notmatch 'Manifest validation succeeded') { throw "winget validate failed for $wdir" }
}
Write-Host "Manifests for kiln $Version written. Commit and push them; then submit winget and Chocolatey (docs\RELEASING.md)."
