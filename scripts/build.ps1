# Dev build: go vet, go test, go build with the version from VERSION -> bin\arwatcher.exe.
# Release steps (file properties, signing, SBOM, Grype, zip) are added in build-release.ps1 later.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  $version = (Get-Content -LiteralPath 'VERSION' -Raw).Trim()
  go vet ./...; if ($LASTEXITCODE) { throw 'go vet failed' }
  go test ./...; if ($LASTEXITCODE) { throw 'go test failed' }
  New-Item -ItemType Directory -Force -Path 'bin' | Out-Null
  go build -trimpath -ldflags "-s -w -X arwatcher/internal/version.Version=$version" -o 'bin\arwatcher.exe' ./cmd/arwatcher
  if ($LASTEXITCODE) { throw 'go build failed' }
  $shown = (& '.\bin\arwatcher.exe' version).Trim()
  if ($shown -notlike "AR Watcher $version *") { throw "version check: '$shown'" }
  $hash = (Get-FileHash -LiteralPath 'bin\arwatcher.exe' -Algorithm SHA256).Hash
  Write-Host "$shown`nbin\arwatcher.exe SHA-256 $hash (unsigned)"
} finally { Pop-Location }
