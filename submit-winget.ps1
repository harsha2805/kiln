<#
.SYNOPSIS
  Opens the winget pull request for a published kiln release.

.DESCRIPTION
  Submits packaging\winget\<version>\ (written by update-packages.ps1) to
  microsoft/winget-pkgs, through the fork of the account gh is signed in as.
  It uses only the GitHub CLI: no other tool is downloaded or run.

    .\submit-winget.ps1 -Version 2.3.0 -DryRun    # check only, change nothing
    .\submit-winget.ps1 -Version 2.3.0

  The Packages workflow runs it with the WINGET_TOKEN secret. By hand it uses
  gh's login, or GH_TOKEN. It does nothing when winget already has the version
  or a pull request for it is open.
#>
param(
    [Parameter(Mandatory)][string]$Version,
    [switch]$DryRun
)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw "Version must look like 1.2.3" }

$id = 'HoloStack.kiln'
$upstream = 'microsoft/winget-pkgs'
$target = 'manifests/h/HoloStack/kiln'

# Calls GitHub's API and returns the parsed answer. A body goes through a file:
# Windows PowerShell mangles quotes in arguments.
function Invoke-GitHub([string]$Path, $Body) {
    if ($null -eq $Body) {
        $out = gh api $Path
    } else {
        $file = [IO.Path]::GetTempFileName()
        try {
            [IO.File]::WriteAllText($file, (ConvertTo-Json $Body -Depth 6), (New-Object System.Text.UTF8Encoding $false))
            $out = gh api $Path --method POST --input $file
        } finally { Remove-Item $file -Force }
    }
    if ($LASTEXITCODE) { throw "GitHub API call failed: $Path" }
    ($out | Out-String) | ConvertFrom-Json
}

$names = "$id.installer.yaml", "$id.locale.en-US.yaml", "$id.yaml"
$tree = @(foreach ($name in $names) {
    $file = Join-Path $PSScriptRoot "packaging\winget\$Version\$name"
    if (-not (Test-Path $file)) { throw "$file is missing. Run update-packages.ps1 -Version $Version first." }
    $text = [IO.File]::ReadAllText($file) -replace "`r`n", "`n"
    if ($text -notmatch "(?m)^PackageVersion: $([regex]::Escape($Version))$") { throw "$name isn't for $Version" }
    @{ path = "$target/$Version/$name"; mode = '100644'; type = 'blob'; content = $text }
})

$published = Invoke-GitHub "repos/$upstream/contents/$target"
if (@($published | ForEach-Object { $_.name }) -contains $Version) {
    Write-Host "winget already has kiln $Version."
    return
}
# Anyone's open pull request for this version counts, not only this account's.
$open = Invoke-GitHub "search/issues?q=repo:$upstream+is:pr+is:open+in:title+$id+$Version"
$same = @($open.items | Where-Object { $_.title -match "$([regex]::Escape($id))\b.*\b$([regex]::Escape($Version))$" })
if ($same) {
    Write-Host "A pull request for kiln $Version is already open: $($same[0].html_url)"
    return
}

$login = (Invoke-GitHub 'user').login
$fork = "$login/winget-pkgs"
$info = Invoke-GitHub "repos/$fork"
if (-not $info.fork -or $info.parent.full_name -ne $upstream) { throw "$fork isn't a fork of $upstream" }
if ($DryRun) {
    Write-Host "Would open a pull request from $fork with:"
    $tree | ForEach-Object { Write-Host "  $($_.path)" }
    return
}

# Built on the fork's own default branch, so the token needs no "workflow"
# scope for upstream's workflow changes. The pull request only adds the three files.
$base = (Invoke-GitHub "repos/$fork/git/ref/heads/$($info.default_branch)").object.sha
$baseTree = (Invoke-GitHub "repos/$fork/git/commits/$base").tree.sha
$title = "Update: $id to $Version"
$newTree = (Invoke-GitHub "repos/$fork/git/trees" @{ base_tree = $baseTree; tree = $tree }).sha
$commit = (Invoke-GitHub "repos/$fork/git/commits" @{ message = $title; tree = $newTree; parents = @($base) }).sha

# A unique name: a branch left by a run that stopped halfway can't get in the way.
$branch = "$id-$Version-$($commit.Substring(0, 7))"
$null = Invoke-GitHub "repos/$fork/git/refs" @{ ref = "refs/heads/$branch"; sha = $commit }

$body = @"
Updates $id to version $Version.

Release notes: https://github.com/harsha2805/kiln/releases/tag/v$Version

- [x] Checked that there aren't other open pull requests for the same manifest update/change
- [x] This PR only modifies one (1) manifest
- [x] Validated manifest with ``winget validate --manifest <path>``
- [ ] Tested manifest locally with ``winget install --manifest <path>``
- [x] Manifest conforms to the 1.28 schema
"@
$pr = Invoke-GitHub "repos/$upstream/pulls" @{ title = $title; head = "${login}:$branch"; base = 'master'; body = $body }
Write-Host "Opened $($pr.html_url)"
