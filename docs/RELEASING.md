# Releasing kiln

A release is an installer, a portable zip and a signed update feed. The installer and zip go on GitHub Releases;
the feed goes on `https://kiln.holostack.in/latest.json`.

## Checklist for every release

1. `CHANGELOG.md`: a dated section, `## [0.2.0] — YYYY-MM-DD`.
2. `.\build-release.ps1 -Version 0.2.0`, and try the installer.
3. Commit and push `main`.
4. `.\publish-release.ps1 -Version 0.2.0`. GitHub builds, signs and publishes it, and the website follows.
5. Wait for the [Packages workflow](https://github.com/harsha2805/kiln/actions/workflows/packages.yml) (about a
   minute). It updates Scoop and submits Chocolatey.
6. `git pull`, for the manifests it committed.
7. **winget, by hand:** `.\submit-winget.ps1 -Version 0.2.0`, signed in to `gh` as the account with the winget-pkgs
   fork. `publish-release.ps1` prints the exact command when it finishes.
8. Chocolatey and winget review each version for some days. Answer any question in the email or pull request.

## Once per machine

- Inno Setup 6, for local builds: `winget install -e --id JRSoftware.InnoSetup --scope user`
- The GitHub CLI, signed in: `gh auth login`
- The release signing key (below) at `%APPDATA%\devstack-release\update-signing-key.pem`, restored from backup.

## Try it locally

Every feature or fix gets its line in `CHANGELOG.md` when it lands, under the version it will ship in. To try the
installer before releasing:

```powershell
.\build-release.ps1 -Version 0.2.0
```

It refuses a version without a `## [0.2.0]` section in `CHANGELOG.md`, runs the tests, builds both exes with the
version stamped in, and writes an unsigned installer, portable zip and `SHA256SUMS.txt` to `dist\release\`. Older
release files move to `dist\release\old\<version>\`. These local files are never published.

## Publish

Released files are built by GitHub Actions, so anyone can trace them back to this repository. They aren't
code-signed, so SmartScreen warns on first run ("More info", then "Run anyway"). Commit and push, then:

`.\publish-release.ps1 -Version 0.2.0` tags the pushed commit `v0.2.0`, pushes the tag and waits. GitHub builds
and tests it ([release.yml](../.github/workflows/release.yml)), signs `latest.json` with the release key, publishes
the release and calls the website, which serves the new version within seconds. No website upload is needed.

| File on the release | What |
|---|---|
| `kiln_setup_<version>.exe` | per-user installer (no admin), adds kiln to the user PATH |
| `kiln_<version>_portable.zip` | both exes and the php/composer shims, for people who don't want an installer |
| `SHA256SUMS.txt` | hashes of the two files above |
| `latest.json` | the update feed, signed; the website copies it to `/latest.json`, where the app reads it |
| `changelog.json` | `CHANGELOG.md` as JSON, for the website's changelog page |

The update notes in Settings → Updates are the changelog section's bold lead-ins (`- **Folder picker.** ...`);
`-Notes` overrides them in the local flow below.

### Package managers

Automatic: when the Release workflow succeeds, [packages.yml](../.github/workflows/packages.yml) runs
`update-packages.ps1` for the new version (it reads the release's published `SHA256SUMS.txt`, never a local build),
commits `bucket\kiln.json` and `packaging\` to main, pushes the Chocolatey package and opens the winget pull
request (`submit-winget.ps1`, only when `WINGET_TOKEN` is set), each in its own job. Pull afterwards: that commit
lands on main. To redo a version, run it from Actions > Packages > Run workflow.

| Manager | Files | How users get the release | Secret |
|---|---|---|---|
| Scoop | `bucket\kiln.json` (the portable zip) | At once: the kiln repository is the bucket (`scoop bucket add kiln https://github.com/harsha2805/kiln`). | none |
| Chocolatey | `packaging\chocolatey\` (package `kiln`) | After Chocolatey's automated tests and moderation (days). Results arrive by email. | `CHOCOLATEY_API_KEY` |
| winget | `packaging\winget\<version>\` (identifier `HoloStack.kiln`) | After the pull request to [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) is merged, from a fork of the account that opens it. | `WINGET_TOKEN`: a token of a separate account that owns a fork of winget-pkgs and can't write to this repository (the job refuses one that can) |

A missing secret skips that job with a warning. Versions already on a package manager, in moderation or in an open
pull request are left alone.

By hand, if the workflow can't: `.\update-packages.ps1 -Version 0.2.0`, commit; `choco pack` and `choco push`
`packaging\chocolatey\kiln.nuspec` with the API key; and `.\submit-winget.ps1 -Version 0.2.0` for winget,
which uses the GitHub CLI's login and that account's fork of winget-pkgs (`-DryRun` only checks).

The winget and Chocolatey packages run the installer with `/NOLAUNCH`, which skips opening kiln at the end:
Chocolatey runs Setup as administrator, and kiln mustn't start elevated. Never test these installs on a machine
with your own kiln installed: Setup's AppId is `kiln`, so it upgrades that install.

### Secrets and protections (once)

The secrets live in the `release` environment (Settings → Environments), which GitHub only lets run from `v*`
tags, so no other workflow, branch or pull request can read them:

| `release` environment secret | Value |
|---|---|
| `DEVSTACK_UPDATE_KEY` | the release key's PEM text (`%APPDATA%\devstack-release\update-signing-key.pem`) |
| `RELEASE_HOOK_TOKEN` | a random token; the same value as `RELEASE_HOOK_TOKEN` in `website\.env.production` |

```powershell
Get-Content -Raw "$env:APPDATA\devstack-release\update-signing-key.pem" | gh secret set DEVSTACK_UPDATE_KEY --env release --repo harsha2805/kiln
```

Rulesets (Settings → Rules): `main` can't be force-pushed or deleted, and only admins can create, move or delete
`v*` tags, the trigger for a signed release. Actions asks for approval before running workflows from outside
contributors' pull requests, and the default workflow token is read-only.

With the key in GitHub, anyone who can push a `v*` tag or change the workflow on `main` can sign an update that
every installed kiln accepts. Keep two-factor authentication on, and don't give others write access lightly.
To sign only on this machine again, delete the `DEVSTACK_UPDATE_KEY` secret: the workflow then stops at a draft
and `publish-release.ps1` signs, attaches `latest.json`, publishes and calls the website itself (it reads the
token from `website\.env.production`).

Without `RELEASE_HOOK_TOKEN` (or if the call fails) the website still picks the release up on its own within a day.
Installers live on GitHub Releases (free bandwidth, visible history); the website only copies the feed.

## How updates work

The app reads `https://kiln.holostack.in/latest.json`:

```json
{
  "version": "0.2.0",
  "url": "https://github.com/harsha2805/kiln/releases/download/v0.2.0/kiln_setup_0.2.0.exe",
  "sha256": "<SHA-256 of the installer>",
  "notes": "Shown in Settings → Updates.",
  "page": "https://kiln.holostack.in",
  "signature": "<Ed25519 signature, added by tools/release>"
}
```

- It checks 30 seconds after launch and then once a day, unless "Check for updates automatically" is off.
  Settings → Updates also has "Check now".
- Nothing installs on its own. **Update now** downloads the installer, checks its SHA-256, stops running
  servers, starts Setup silently and quits. Setup reopens kiln, which starts the servers again.
- Portable copies open `page` instead.
- `url` and `page` must be `https://`. The app refuses a feed without a valid signature from a key in
  `update.TrustedKeys` (`internal/update/update.go`).

Setup, interactive or silent, first runs `kiln-app.exe --quit` from the old install. That closes the app,
stops the servers and waits, so no program file is in use when it is replaced. The uninstaller does the same,
removes the PATH entry, the sign-in entry and `%LOCALAPPDATA%\kiln`, and keeps the stack folder.

## Release signing key

The signature covers `version`, `url`, `sha256`, `page` and `notes`, so **never edit `latest.json` by hand after
signing**. Re-run `go run ./tools/release sign dist\release\latest.json` instead.

- The private key lives outside the repo at `%APPDATA%\devstack-release\update-signing-key.pem` (or the path
  in `DEVSTACK_UPDATE_KEY`). **Back it up offline**, for example in a password manager or on an encrypted USB
  drive. Never commit it.
- `go run ./tools/release check` confirms the key matches the app; `publish-release.ps1` signs with it.
- **Rotating:** generate a new key (`keygen` with a fresh `DEVSTACK_UPDATE_KEY` path), add its public key to
  `update.TrustedKeys` next to the old one, and ship a release signed with the old key. Sign with the new key
  from the release after that.
- **Lost key:** released apps can't verify new feeds. Add a new key as above; existing users have to install
  that release by hand.

## Testing an installer without touching your own setup

Build the installer with a separate settings folder and point the app at it:

```powershell
$t = "$env:TEMP\kiln-test"
& "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe" /DAppVersion=0.0.1 /DBin=..\dist "/DAppData=$t\appdata" "/O$t" installer\kiln.iss
$env:KILN_APPDATA = "$t\appdata"
& "$t\kiln_setup_0.0.1.exe" /SILENT "/DIR=$t\app"
```

The install still registers itself under "kiln" (uninstall entry, user PATH, sign-in entry), so uninstall it
afterwards from the same shell.
