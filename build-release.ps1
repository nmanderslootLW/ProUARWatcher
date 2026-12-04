<#
.SYNOPSIS
  Release build of AR Watcher: dist\ARWatcher-v<VERSION>.zip plus evidence in audit-evidence\v<VERSION>\.

.DESCRIPTION
  Order (Sparks checklist v5 sections 4-7, 9; every step stops the build when it fails). Adapted from SessionLab's
  build-release.ps1.
    1. Preconditions: VERSION is MAJOR.MINOR.PATCH, CHANGELOG.md has a '## <VERSION>' entry, Go matches the go.mod
       pin, the PrimeUI key file exists, no uncommitted changes, no release zip for this version yet (-Force
       replaces it).
    2. Frontend: npm ci, adherence check (Spark Standards lint rules), ng build into internal\web\dist.
    3. Grype database: `grype db update`, then `grype db status`; built at most -MaxDbAgeDays ago. Never bypassed.
    4. SBOM: Syft scans the Go modules (arwatcher and cmd\desktop) and frontend\ separately; scripts\merge-sbom.js
       merges them (plus the vendored fonts) into legal\bom.cdx.json, scripts\gen-third-party-notices.js writes
       legal\THIRD-PARTY-NOTICES.txt.
    5. Grype scans that SBOM (the one that ships): any Critical or High stops the release. Nothing is filtered out.
    6. Exes: go vet, go test, icon and file properties (goversioninfo), go build -trimpath with the version; smoke
       test (`arwatcher.exe version`, file properties); signing with the lab certificate when it is in the store.
    7. Bundle + zip + SHA256SUMS, and the evidence (Grype report, DB status, tool versions, SBOM gaps, hashes).

  The zip is INTERNAL - LIQUIDWARE ONLY. It never contains rules-knowledge.json (internal lab knowledge), only the
  public rules-knowledge.example.json.
#>
[CmdletBinding()]
param(
  [int]$MaxDbAgeDays = 3,
  [switch]$Force
)

$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$started = Get-Date

function Step([string]$s) { Write-Host "`n== $s" -ForegroundColor Cyan }
function Native([scriptblock]$cmd, [string]$what) {
  & $cmd
  if ($LASTEXITCODE -ne 0) { throw "$what failed (exit code $LASTEXITCODE)" }
}
function Write-Utf8([string]$path, [string]$text) {
  [IO.File]::WriteAllText($path, $text, (New-Object Text.UTF8Encoding($false)))
}
function Find-Tool([string]$name, [string]$wingetDir) {
  $c = Get-Command $name -ErrorAction SilentlyContinue
  if ($c) { return $c.Source }
  $p = Join-Path $env:LOCALAPPDATA "Microsoft\WinGet\Packages\$wingetDir\$name.exe"
  if (Test-Path -LiteralPath $p) { return $p }
  throw "$name not found (winget install Anchore.$((Get-Culture).TextInfo.ToTitleCase($name)))"
}

# ---------------------------------------------------------------- 1. preconditions
Step '1/7 preconditions'
$version = (Get-Content -Raw -LiteralPath (Join-Path $root 'VERSION')).Trim()
if ($version -notmatch '^(\d+)\.(\d+)\.(\d+)$') { throw "VERSION '$version' is not MAJOR.MINOR.PATCH" }
$verMajor, $verMinor, $verPatch = $Matches[1], $Matches[2], $Matches[3]
if (-not (Select-String -LiteralPath (Join-Path $root 'CHANGELOG.md') -Pattern ('^## ' + [regex]::Escape($version) + '\b') -Quiet)) {
  throw "CHANGELOG.md has no '## $version' entry (checklist v5 section 6)"
}
$goWant = 'go' + (Select-String -LiteralPath (Join-Path $root 'go.mod') -Pattern '^go (\S+)').Matches[0].Groups[1].Value
$goHave = (& go env GOVERSION)
if ($goHave -ne $goWant) { throw "Go is $goHave, go.mod pins ${goWant}: install $goWant (reproducible build)" }
if (-not (Test-Path -LiteralPath (Join-Path $root 'frontend\src\app\core\primeui-license.ts'))) {
  throw 'frontend\src\app\core\primeui-license.ts is missing (PrimeUI key; see the .example.ts next to it)'
}
# the files this build writes itself (SBOM, notices, evidence) may differ from git: a rebuild regenerates them
$dirty = (& git -C $root status --porcelain | Where-Object { $_ -notmatch ' (legal/bom\.cdx\.json|legal/THIRD-PARTY-NOTICES\.txt|audit-evidence/)' }) -join "`n"
if ($dirty) { throw "uncommitted changes: commit first, the release is built from what is in git`n$dirty" }
$commit = (& git -C $root rev-parse --short HEAD).Trim()
$name = "ARWatcher-v$version"
$distDir = Join-Path $root 'dist'
$bundle = Join-Path $distDir $name
$zip = Join-Path $distDir "$name.zip"
if ((Test-Path -LiteralPath $zip) -and -not $Force) { throw "$zip already exists: bump VERSION, or pass -Force to rebuild this version" }
$syft = Find-Tool 'syft' 'Anchore.Syft_Microsoft.Winget.Source_8wekyb3d8bbwe'
$grype = Find-Tool 'grype' 'Anchore.Grype_Microsoft.Winget.Source_8wekyb3d8bbwe'
$goversioninfo = (Get-Command goversioninfo -ErrorAction SilentlyContinue).Source
if (-not $goversioninfo) { $goversioninfo = Join-Path (& go env GOPATH) 'bin\goversioninfo.exe' }
if (-not (Test-Path -LiteralPath $goversioninfo)) { throw 'goversioninfo not found (go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo)' }
$evidence = Join-Path $root "audit-evidence\v$version"
New-Item -ItemType Directory -Force -Path $evidence | Out-Null
Write-Host "AR Watcher $version ($commit), $goHave, node $(& node --version)"

# ---------------------------------------------------------------- 2. frontend
Step '2/7 frontend (npm ci, adherence check, ng build)'
Push-Location (Join-Path $root 'frontend')
try {
  Native { npm ci --no-audit --no-fund } 'npm ci'
  Native { node (Join-Path $root 'scripts\adherence-check.js') } 'adherence check (Spark Standards lint rules)'
  Native { npx ng build } 'ng build'
} finally { Pop-Location }
New-Item -ItemType File -Force -Path (Join-Path $root 'internal\web\dist\.gitkeep') | Out-Null

# ---------------------------------------------------------------- 3. Grype database
Step '3/7 Grype database update and age check'
Native { & $grype db update } 'grype db update'
$dbJson = (& $grype db status -o json) -join "`n"
if ($LASTEXITCODE -ne 0) { throw 'grype db status failed' }
$db = $dbJson | ConvertFrom-Json
$dbBuilt = [DateTimeOffset]::Parse($db.built).UtcDateTime
$dbAge = (Get-Date).ToUniversalTime() - $dbBuilt
if (-not $db.valid) { throw 'Grype reports its database as not valid' }
if ($dbAge.TotalDays -gt $MaxDbAgeDays) { throw ("Grype database built {0:u} is {1:N1} days old (max {2}): the update did not take effect" -f $dbBuilt, $dbAge.TotalDays, $MaxDbAgeDays) }
Write-Utf8 (Join-Path $evidence 'grype-db-status.json') $dbJson
Write-Host ("database schema {0}, built {1:u} ({2:N1} days old)" -f $db.schemaVersion, $dbBuilt, $dbAge.TotalDays)

# ---------------------------------------------------------------- 4. SBOM + notices
Step '4/7 SBOM (Syft) and third-party notices'
$env:SYFT_GOLANG_SEARCH_LOCAL_MOD_CACHE_LICENSES = 'true'
try {
  # Go: go.mod and go.sum of both modules only (a whole-repo scan would also catalogue built exes and node_modules)
  $goScan = Join-Path $env:TEMP "arwatcher-go-scan-$PID"
  if (Test-Path -LiteralPath $goScan) { Remove-Item -LiteralPath $goScan -Recurse -Force }
  New-Item -ItemType Directory -Force -Path (Join-Path $goScan 'cmd\desktop') | Out-Null
  Copy-Item -LiteralPath (Join-Path $root 'go.mod'), (Join-Path $root 'go.sum') -Destination $goScan
  Copy-Item -LiteralPath (Join-Path $root 'cmd\desktop\go.mod'), (Join-Path $root 'cmd\desktop\go.sum') -Destination (Join-Path $goScan 'cmd\desktop')
  try { Native { & $syft "dir:$goScan" -q -o "cyclonedx-json=$(Join-Path $root 'legal\.go-sbom.json')" } 'syft (Go)' }
  finally { Remove-Item -LiteralPath $goScan -Recurse -Force -ErrorAction SilentlyContinue }
  Native { & $syft "dir:$(Join-Path $root 'frontend')" --exclude './node_modules/**' --exclude './.angular/**' -q -o "cyclonedx-json=$(Join-Path $root 'legal\.frontend-sbom.json')" } 'syft (frontend)'
} finally { Remove-Item Env:\SYFT_GOLANG_SEARCH_LOCAL_MOD_CACHE_LICENSES -ErrorAction SilentlyContinue }
Native { node (Join-Path $root 'scripts\merge-sbom.js') } 'merge-sbom.js'
Native { node (Join-Path $root 'scripts\gen-third-party-notices.js') } 'gen-third-party-notices.js'
Remove-Item -LiteralPath (Join-Path $root 'legal\.go-sbom.json'), (Join-Path $root 'legal\.frontend-sbom.json') -ErrorAction SilentlyContinue
$sbomPath = Join-Path $root 'legal\bom.cdx.json'
$sbom = Get-Content -Raw -LiteralPath $sbomPath | ConvertFrom-Json
if ($sbom.metadata.component.version -ne $version) { throw "SBOM metadata version $($sbom.metadata.component.version) is not $version" }
foreach ($must in 'github.com/wailsapp/wails/v2', 'primeng', '@angular/core', 'golang.org/x/sys') {
  if (-not ($sbom.components | Where-Object name -eq $must)) { throw "SBOM has no ${must}: the scan missed a module" }
}
Move-Item -LiteralPath (Join-Path $root 'legal\.sbom-gaps.txt') -Destination (Join-Path $evidence 'sbom-gaps.txt') -Force
$licIds = @($sbom.components | ForEach-Object { $_.licenses } | ForEach-Object { if ($_.license.id) { $_.license.id } elseif ($_.license.name) { $_.license.name } elseif ($_.expression) { $_.expression } }) | Sort-Object -Unique
$licIds | Out-File -LiteralPath (Join-Path $evidence 'licence-summary.txt') -Encoding utf8
Write-Host "licences: $($licIds -join ', ')"

# ---------------------------------------------------------------- 5. Grype gate
Step '5/7 Grype scan of the shipped SBOM'
$grypeOut = Join-Path $evidence 'grype-result.json'
$grypeJson = (& $grype "sbom:$sbomPath" -q -o json) -join "`n"
if ($LASTEXITCODE -ne 0) { throw 'grype scan failed' }
Write-Utf8 $grypeOut $grypeJson
$scan = Get-Content -Raw -LiteralPath $grypeOut | ConvertFrom-Json
$bySev = @($scan.matches) | Group-Object { $_.vulnerability.severity } | ForEach-Object { "$($_.Name)=$($_.Count)" }
$blocking = @($scan.matches | Where-Object { $_.vulnerability.severity -in 'Critical', 'High' })
Write-Host "findings: $(if ($bySev) { $bySev -join ', ' } else { 'none' })"
if ($blocking.Count) {
  $blocking | ForEach-Object { Write-Host ("  {0} {1} in {2}@{3} (fix: {4})" -f $_.vulnerability.severity, $_.vulnerability.id, $_.artifact.name, $_.artifact.version, ($_.vulnerability.fix.versions -join ',')) -ForegroundColor Red }
  throw "Release stopped: $($blocking.Count) Critical/High finding(s). Upgrade the component (checklist v5 section 5); see $grypeOut"
}

# ---------------------------------------------------------------- 6. exes
Step '6/7 exes (vet, test, file properties, build, smoke test, signing)'
function Write-Resource([string]$dir, [string]$exeName, [string]$description) {
  $vi = (Get-Content -Raw -LiteralPath (Join-Path $root 'assets\versioninfo.template.json')) -replace '__MAJOR__', $verMajor -replace '__MINOR__', $verMinor `
    -replace '__PATCH__', $verPatch -replace '__VERSION__', $version -replace '__NAME__', $exeName -replace '__DESCRIPTION__', $description
  Set-Content -LiteralPath (Join-Path $dir 'versioninfo.json') -Value $vi -NoNewline
  Push-Location $dir
  try { Native { & $goversioninfo -64 -o resource_windows_amd64.syso versioninfo.json } "goversioninfo ($exeName)" }
  finally { Remove-Item -LiteralPath 'versioninfo.json' -ErrorAction SilentlyContinue; Pop-Location }
}
if (Test-Path -LiteralPath $bundle) { Remove-Item -LiteralPath $bundle -Recurse -Force }
New-Item -ItemType Directory -Force -Path $bundle | Out-Null
$exe = Join-Path $bundle 'arwatcher.exe'
$deskExe = Join-Path $bundle 'arwatcher-viewer.exe'
Push-Location $root
try {
  Native { go vet ./... } 'go vet'
  Native { go test -count=1 ./... } 'go test'
  Write-Resource (Join-Path $root 'cmd\arwatcher') 'arwatcher' 'AR Watcher (collector, recommender and viewer)'
  Native { go build -trimpath -ldflags "-s -w -X arwatcher/internal/version.Version=$version" -o $exe ./cmd/arwatcher } 'go build'
} finally { Pop-Location }
Write-Resource (Join-Path $root 'cmd\desktop') 'arwatcher-viewer' 'AR Watcher (viewer window)'
Push-Location (Join-Path $root 'cmd\desktop')
try {
  Native { go vet . } 'go vet (desktop)'
  Native { go build -trimpath -tags production -ldflags '-s -w -H=windowsgui' -o $deskExe . } 'go build (desktop)'
} finally { Pop-Location }
$shown = (& $exe version).Trim()
if ($shown -notlike "AR Watcher $version *") { throw "smoke test: arwatcher.exe version printed '$shown'" }
foreach ($f in $exe, $deskExe) {
  $fv = (Get-Item -LiteralPath $f).VersionInfo.ProductVersion
  if ($fv -ne $version) { throw "$(Split-Path $f -Leaf) file properties say '$fv', not $version" }
}
$check = @("$shown", "file properties ProductVersion: $version (arwatcher.exe, arwatcher-viewer.exe)")

# Lab code signing (Nico, 2026-12-04: an own self-signed certificate for AR Watcher, not SessionLab's). Signed when
# the certificate is in the build account's store; lab machines trust it only after it is imported there (a security
# setting, never done by this build). Without the certificate the build goes on unsigned, with a warning.
$signSubject = 'CN=AR Watcher Lab Code Signing (Internal - Liquidware only)'
$signCert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert -ErrorAction SilentlyContinue | Where-Object { $_.Subject -eq $signSubject -and $_.NotAfter -gt (Get-Date) } | Select-Object -First 1
$signed = $false
if ($signCert) {
  foreach ($f in $exe, $deskExe) {
    $sig = Set-AuthenticodeSignature -FilePath $f -Certificate $signCert -HashAlgorithm SHA256
    if (-not $sig.SignerCertificate -or $sig.SignerCertificate.Thumbprint -ne $signCert.Thumbprint) { throw "signing $f failed: $($sig.StatusMessage)" }
  }
  $shown = (& $exe version).Trim()
  if ($shown -notlike "AR Watcher $version *") { throw "smoke test after signing: arwatcher.exe version printed '$shown'" }
  Export-Certificate -Cert $signCert -FilePath (Join-Path $bundle 'arwatcher-lab-codesign.cer') | Out-Null
  $check += "signed with $signSubject ($($signCert.Thumbprint))"
  $signed = $true
  Write-Host "signed: arwatcher.exe, arwatcher-viewer.exe ($($signCert.Thumbprint))"
} else {
  $check += 'not signed: lab code-signing certificate not in the store'
  Write-Warning 'lab code-signing certificate not found: arwatcher.exe and arwatcher-viewer.exe stay unsigned'
}
Write-Utf8 (Join-Path $evidence 'version-check.txt') ($check -join "`r`n")

# ---------------------------------------------------------------- 7. bundle, zip, evidence
Step '7/7 bundle, zip and evidence'
Copy-Item -LiteralPath (Join-Path $root 'legal\Spark_License.pdf') -Destination $bundle
Copy-Item -LiteralPath $sbomPath -Destination $bundle
Copy-Item -LiteralPath (Join-Path $root 'legal\THIRD-PARTY-NOTICES.txt') -Destination $bundle
Copy-Item -LiteralPath (Join-Path $root 'docs\release-README.md') -Destination (Join-Path $bundle 'README.md')
Copy-Item -LiteralPath (Join-Path $root 'CHANGELOG.md') -Destination $bundle
Copy-Item -LiteralPath (Join-Path $root 'rules-knowledge.example.json') -Destination $bundle
$internal = @"
INTERNAL - LIQUIDWARE ONLY

AR Watcher $version. A Liquidware Sparks Tool (community/field-contributed, not a Liquidware commercial product,
provided AS IS). Share with Liquidware colleagues through internal channels only; lab and test machines only.
"@
Write-Utf8 (Join-Path $bundle 'INTERNAL.txt') $internal
if (Get-ChildItem -LiteralPath $bundle -Filter 'rules-knowledge.json' -Recurse) { throw 'rules-knowledge.json (internal knowledge) must never be in the zip' }
$sums = @(Get-ChildItem -LiteralPath $bundle -File -Recurse | ForEach-Object {
    $rel = $_.FullName.Substring($bundle.Length + 1).Replace('\', '/')
    [pscustomobject]@{ Rel = $rel; Line = '{0}  {1}' -f (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLower(), $rel }
  } | Sort-Object Rel | ForEach-Object Line)
$sums | Out-File -LiteralPath (Join-Path $bundle 'SHA256SUMS.txt') -Encoding ascii
if (Test-Path -LiteralPath $zip) { Remove-Item -LiteralPath $zip -Force }
Compress-Archive -Path (Join-Path $bundle '*') -DestinationPath $zip
$zipHash = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash.ToLower()

$sums | Out-File -LiteralPath (Join-Path $evidence 'SHA256SUMS.txt') -Encoding ascii
[ordered]@{
  product = 'AR Watcher'; version = $version; commit = $commit; built = $started.ToUniversalTime().ToString('o')
  go = $goHave; node = (& node --version); syft = ((& $syft version) | Select-String '^Version').ToString().Split(':')[1].Trim()
  grype = ((& $grype version) | Select-String '^Version').ToString().Split(':')[1].Trim()
  grypeDb = [ordered]@{ schema = $db.schemaVersion; built = $db.built; ageDays = [math]::Round($dbAge.TotalDays, 2) }
  findings = [ordered]@{ critical = @($scan.matches | Where-Object { $_.vulnerability.severity -eq 'Critical' }).Count; high = @($scan.matches | Where-Object { $_.vulnerability.severity -eq 'High' }).Count; all = @($scan.matches).Count }
  adherence = 'scripts\adherence-check.js: the restricted-syntax rules of spark-ui/lint/adherence.oxlintrc.json on frontend/src/**/*.ts, 0 findings'
  signed = $signed
  sbomComponents = @($sbom.components).Count
  sbomValidation = 'structural: name, version, purl and licence present per component (merge-sbom.js, gaps in sbom-gaps.txt); full CycloneDX 1.6 JSON-schema validation not run yet'
  zip = "dist/$name.zip"; zipSha256 = $zipHash
  zipFiles = @(Get-ChildItem -LiteralPath $bundle -File -Recurse | ForEach-Object { $_.FullName.Substring($bundle.Length + 1).Replace('\', '/') } | Sort-Object)
} | ConvertTo-Json -Depth 4 | ForEach-Object { Write-Utf8 (Join-Path $evidence 'release-summary.json') $_ }

Write-Host "`nDone: $zip" -ForegroundColor Green
Write-Host "SHA-256: $zipHash"
Write-Host "Evidence: $evidence"
