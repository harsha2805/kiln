<#
.SYNOPSIS
  Refreshes internal\certs\mozilla-cacert.pem, the CA list kiln gives PHP.

.DESCRIPTION
  Downloads Mozilla's root certificates as curl publishes them
  (https://curl.se/docs/caextract.html) and checks the file against the
  SHA-256 curl publishes next to it before replacing the embedded copy.
  Run it before a release now and then (curl updates the list a few times a
  year), then `go test ./internal/certs` and commit the file.
#>
$ErrorActionPreference = 'Stop'
$dest = Join-Path $PSScriptRoot '..\internal\certs\mozilla-cacert.pem'
$tmp = Join-Path ([IO.Path]::GetTempPath()) "kiln-cacert-$([guid]::NewGuid().ToString('n')).pem"
try {
    Invoke-WebRequest 'https://curl.se/ca/cacert.pem' -OutFile $tmp -UseBasicParsing
    # .Content is a byte array for this file in Windows PowerShell, so read it as text.
    $sum = (Invoke-WebRequest 'https://curl.se/ca/cacert.pem.sha256' -UseBasicParsing).RawContentStream.ToArray()
    $want = ([Text.Encoding]::ASCII.GetString($sum).Trim() -split '\s+')[0].ToLower()
    $got = (Get-FileHash $tmp -Algorithm SHA256).Hash.ToLower()
    if ($got -ne $want) { throw "cacert.pem SHA-256 is $got, curl.se says $want; not replacing." }
    $date = (Select-String -Path $tmp -Pattern '^## Certificate data from Mozilla as of: (.+)$' | Select-Object -First 1).Matches.Groups[1].Value
    Move-Item $tmp $dest -Force
    Write-Host "mozilla-cacert.pem updated (Mozilla data as of $date, sha256 $got)." -ForegroundColor Green
} finally {
    Remove-Item $tmp -ErrorAction SilentlyContinue
}
