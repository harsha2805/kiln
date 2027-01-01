$ErrorActionPreference = 'Stop'
$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = 'https://github.com/harsha2805/kiln/releases/download/v2.5.1/kiln_setup_2.5.1.exe'
  checksum64     = '97F8132FC1911778A38FA30FD0862EF396247773CD0DD151CD868F9F20B465B9'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs