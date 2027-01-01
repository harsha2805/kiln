$ErrorActionPreference = 'Stop'
$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  fileType       = 'exe'
  url64bit       = 'https://github.com/harsha2805/kiln/releases/download/v2.4.0/kiln_setup_2.4.0.exe'
  checksum64     = 'F7EF6CC19CDC5B14DCE35D6676546B98DD191DD82EF7A5A70B78B6634435A265'
  checksumType64 = 'sha256'
  silentArgs     = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOLAUNCH'
  validExitCodes = @(0)
}
Install-ChocolateyPackage @packageArgs