$ErrorActionPreference = 'Stop'
$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = 'https://github.com/harsha2805/kiln/releases/download/v2.2.4/kiln_setup_2.2.4.exe'
  checksum64     = '2056EB5AE7B40BB07B702B4EC0F566BA2B7D91EBB57A6BA7C34AD18EA684EF6E'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs