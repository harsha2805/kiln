$ErrorActionPreference = 'Stop'
$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = 'https://github.com/harsha2805/kiln/releases/download/v2.5.0/kiln_setup_2.5.0.exe'
  checksum64     = '22B99CF4815FA732364A47C6649F1D0255484F20B45075BD925ECB3936E67855'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs