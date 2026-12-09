$ErrorActionPreference = 'Stop'

$packageArgs = @{
  PackageName    = $env:ChocolateyPackageName
  UnzipLocation  = Split-Path -Parent $MyInvocation.MyCommand.Definition
  Url64bit       = '__URL64__'
  Checksum64     = '__CHECKSUM64__'
  ChecksumType64 = 'sha256'
}

Install-ChocolateyZipPackage @packageArgs
