# Dev build: go vet, go test, go build with the version from VERSION -> bin\arwatcher.exe.
# Release steps (file properties, signing, SBOM, Grype, zip) are added in build-release.ps1 later.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  $version = (Get-Content -LiteralPath 'VERSION' -Raw).Trim()
  # Viewer frontend (Angular + spark-ui) -> internal/web/dist, embedded in the exe. Needs frontend\node_modules and the
  # gitignored frontend\src\app\core\primeui-license.ts (see primeui-license.example.ts).
  Push-Location 'frontend'
  try {
    npx ng build; if ($LASTEXITCODE) { throw 'frontend build failed' }
  } finally { Pop-Location }
  New-Item -ItemType File -Force -Path 'internal\web\dist\.gitkeep' | Out-Null # ng build empties the folder
  go vet ./...; if ($LASTEXITCODE) { throw 'go vet failed' }
  go test ./...; if ($LASTEXITCODE) { throw 'go test failed' }
  New-Item -ItemType Directory -Force -Path 'bin' | Out-Null
  go build -trimpath -ldflags "-s -w -X arwatcher/internal/version.Version=$version" -o 'bin\arwatcher.exe' ./cmd/arwatcher
  if ($LASTEXITCODE) { throw 'go build failed' }
  $shown = (& '.\bin\arwatcher.exe' version).Trim()
  if ($shown -notlike "AR Watcher $version *") { throw "version check: '$shown'" }
  $hash = (Get-FileHash -LiteralPath 'bin\arwatcher.exe' -Algorithm SHA256).Hash
  Write-Host "$shown`nbin\arwatcher.exe SHA-256 $hash (unsigned)"
  # Desktop window (own module, Wails): never part of arwatcher.exe, which is also the collector on the clients.
  Push-Location 'cmd\desktop'
  try {
    go vet .; if ($LASTEXITCODE) { throw 'go vet (desktop) failed' }
    go build -trimpath -tags production -ldflags '-s -w -H=windowsgui' -o '..\..\bin\arwatcher-viewer.exe' .
    if ($LASTEXITCODE) { throw 'go build (desktop) failed' }
  } finally { Pop-Location }
  $hash = (Get-FileHash -LiteralPath 'bin\arwatcher-viewer.exe' -Algorithm SHA256).Hash
  Write-Host "bin\arwatcher-viewer.exe SHA-256 $hash (unsigned)"
} finally { Pop-Location }
