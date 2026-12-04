# Dev build: go vet, go test, go build with the version from VERSION -> bin\arwatcher.exe and bin\arwatcher-viewer.exe,
# both with the icon (assets\arwatcher.ico) and file properties (goversioninfo -> resource_windows_amd64.syso).
# Release steps (signing, SBOM, Grype, zip) are added in build-release.ps1 later.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  $version = (Get-Content -LiteralPath 'VERSION' -Raw).Trim()
  $major, $minor, $patch = ($version -split '[.-]')[0..2]
  $goversioninfo = (Get-Command goversioninfo -ErrorAction SilentlyContinue).Source
  if (-not $goversioninfo) { $goversioninfo = Join-Path (& go env GOPATH) 'bin\goversioninfo.exe' }
  if (-not (Test-Path -LiteralPath $goversioninfo)) { throw 'goversioninfo not found (go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo)' }
  # Writes resource_windows_amd64.syso (icon + file properties) into a command folder; go build links it in.
  function Write-Resource([string]$dir, [string]$name, [string]$description) {
    $vi = (Get-Content -Raw -LiteralPath 'assets\versioninfo.template.json') -replace '__MAJOR__', $major -replace '__MINOR__', $minor `
      -replace '__PATCH__', $patch -replace '__VERSION__', $version -replace '__NAME__', $name -replace '__DESCRIPTION__', $description
    Set-Content -LiteralPath (Join-Path $dir 'versioninfo.json') -Value $vi -NoNewline
    Push-Location $dir
    try {
      & $goversioninfo -64 -o resource_windows_amd64.syso versioninfo.json
      if ($LASTEXITCODE) { throw "goversioninfo failed in $dir" }
    } finally { Remove-Item -LiteralPath 'versioninfo.json' -ErrorAction SilentlyContinue; Pop-Location }
  }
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
  Write-Resource 'cmd\arwatcher' 'arwatcher' 'AR Watcher (collector, recommender and viewer)'
  go build -trimpath -ldflags "-s -w -X arwatcher/internal/version.Version=$version" -o 'bin\arwatcher.exe' ./cmd/arwatcher
  if ($LASTEXITCODE) { throw 'go build failed' }
  $shown = (& '.\bin\arwatcher.exe' version).Trim()
  if ($shown -notlike "AR Watcher $version *") { throw "version check: '$shown'" }
  $fileVer = (Get-Item -LiteralPath 'bin\arwatcher.exe').VersionInfo.ProductVersion
  if ($fileVer -ne $version) { throw "arwatcher.exe file properties say '$fileVer', not $version" }
  $hash = (Get-FileHash -LiteralPath 'bin\arwatcher.exe' -Algorithm SHA256).Hash
  Write-Host "$shown`nbin\arwatcher.exe SHA-256 $hash (unsigned)"
  # Desktop window (own module, Wails): never part of arwatcher.exe, which is also the collector on the clients.
  Write-Resource 'cmd\desktop' 'arwatcher-viewer' 'AR Watcher (viewer window)'
  Push-Location 'cmd\desktop'
  try {
    go vet .; if ($LASTEXITCODE) { throw 'go vet (desktop) failed' }
    go build -trimpath -tags production -ldflags '-s -w -H=windowsgui' -o '..\..\bin\arwatcher-viewer.exe' .
    if ($LASTEXITCODE) { throw 'go build (desktop) failed' }
  } finally { Pop-Location }
  $hash = (Get-FileHash -LiteralPath 'bin\arwatcher-viewer.exe' -Algorithm SHA256).Hash
  Write-Host "bin\arwatcher-viewer.exe SHA-256 $hash (unsigned)"
} finally { Pop-Location }
