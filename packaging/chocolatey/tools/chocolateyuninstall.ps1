$ErrorActionPreference = 'Stop'
[array]$keys = Get-UninstallRegistryKey -SoftwareName 'kiln'
if ($keys.Count -eq 1) {
  Uninstall-ChocolateyPackage -PackageName $env:ChocolateyPackageName -FileType 'exe' `
    -SilentArgs '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -File ($keys[0].UninstallString -replace '"', '')
} elseif ($keys.Count -eq 0) {
  Write-Warning 'kiln is already uninstalled.'
} else {
  Write-Warning "Found $($keys.Count) kiln entries; uninstall kiln from Windows Settings > Apps."
}