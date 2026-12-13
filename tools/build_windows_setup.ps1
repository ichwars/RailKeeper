param(
  [Parameter(Mandatory)][string]$PackageDir,
  [Parameter(Mandatory)][string]$CompilerPath
)

$ErrorActionPreference = 'Stop'
if (-not $IsWindows) { throw 'Inno Setup must run on Windows.' }
$repo = Split-Path $PSScriptRoot -Parent
$package = (Resolve-Path -LiteralPath $PackageDir).Path
$compiler = (Resolve-Path -LiteralPath $CompilerPath).Path
$setupDir = Join-Path $repo 'dist\windows-setup'
$brandDir = Join-Path $setupDir 'brand'
$server = Join-Path $package 'RailKeeper.exe'
$version = [Diagnostics.FileVersionInfo]::GetVersionInfo($server).ProductVersion
if ($version -cnotmatch '^[0-9]+(\.[0-9]+){2,3}(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$') {
  throw 'The verified Windows payload has no valid RailKeeper version.'
}
if ($env:GITHUB_REF_TYPE -eq 'tag' -and $env:GITHUB_REF_NAME -cne "v$version") {
  throw 'The Windows Setup version differs from the release tag.'
}
$numericVersion = ($version -split '-', 2)[0]
if (($numericVersion -split '\.').Count -eq 3) { $numericVersion += '.0' }

. (Join-Path $PSScriptRoot 'windows_package_validation.ps1')
Assert-RailKeeperPackageDirectory -PackageDir $package
Assert-RailKeeperExecutableVersion -ExePath $server -Version $version
Assert-RailKeeperExecutableVersion -ExePath (Join-Path $package 'Start RailKeeper.exe') -Version $version -MetadataOnly

$sourceBrand = Join-Path $repo 'frontend\public\brand'
$previousGoCache = $env:GOCACHE
try {
  $env:GOCACHE = Join-Path $repo '.cache\go-build'
  $mark = Join-Path $sourceBrand 'railkeeper-mark.png'
  $logo = Join-Path $sourceBrand 'railkeeper-logo.png'
  & go -C (Join-Path $PSScriptRoot 'windows-resources') run -mod=readonly . setup-assets $mark $logo $brandDir
  if ($LASTEXITCODE -ne 0) { throw 'The Windows Setup brand assets could not be generated.' }
} finally {
  $env:GOCACHE = $previousGoCache
}

$setup = Join-Path $setupDir "RailKeeper-windows-x64-setup-v$version.exe"
if (Test-Path -LiteralPath $setup) { Remove-Item -LiteralPath $setup -Force }
$script = Join-Path $repo 'deploy\windows\railkeeper.iss'
& $compiler "/O$setupDir" "/DRKVersion=$version" "/DRKNumericVersion=$numericVersion" "/DRKPayload=$package" "/DRKBrandDir=$brandDir" $script
if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $setup -PathType Leaf)) {
  throw 'The RailKeeper Setup compiler did not produce the expected installer.'
}
$setupInfo = [Diagnostics.FileVersionInfo]::GetVersionInfo($setup)
# Inno Setup pads the version-resource strings with spaces.
$productName = ([string]$setupInfo.ProductName).TrimEnd()
$productVersion = ([string]$setupInfo.ProductVersion).TrimEnd()
if ($productName -cne 'RailKeeper' -or $productVersion -cne $version) {
  throw "Unexpected Setup metadata (ProductName='$productName', ProductVersion='$productVersion')."
}
if ((Get-AuthenticodeSignature -LiteralPath $setup).Status -ne 'NotSigned') {
  throw 'The Setup Authenticode status does not match the unsigned release policy.'
}
Write-Host "Verified Windows Setup: $setup"
