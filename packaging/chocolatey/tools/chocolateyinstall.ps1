$ErrorActionPreference = 'Stop'
$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = 'https://github.com/harsha2805/kiln/releases/download/v2.3.0/kiln_setup_2.3.0.exe'
  checksum64     = '784586DEC23F97DACF0980C2E3D4A0EDB78EEFCB39B6338718F8F2182D94FBEF'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs