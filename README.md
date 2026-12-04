# AR Watcher

Internal - Liquidware only.

AR Watcher records which programs start on Windows clients during a learning period and recommends ProfileUnity
Application Restrictions rules for "deny all, except" mode, with the reason for each rule, as a configuration the
ProfileUnity Management Console can import.

**Status:** lab use (see `CHANGELOG.md` and `DESIGN.md`). Lab and test machines only.

## Use

1. On each lab client, elevated: `arwatcher.exe install [--results \\server\share\results]` (Windows service under
   LocalSystem). With `--results` the collection is mirrored to `<share>\<computer>\` every 10 minutes.
2. Let users work for the learning period.
3. On the admin machine (no elevation), either
   - `arwatcher.exe recommend <files or folders> --name <Name> [--exclude <path prefix>] [--since <time>]` → `recommendation.json`,
     `report.html`, `Configuration-ARWatcher-<Name>.json`; or
   - `arwatcher-viewer.exe <files or folders> --name <Name> [--out <folder>]`: the rule viewer in its own window
     (`arwatcher.exe view` with the same arguments opens it in the browser instead). Start from the proposal, switch,
     edit and add rules, see per program what the set does, save the set and export the same three files. Without
     arguments the window opens the last recording again; *Refresh* reads it again while the window stays open and marks what came in since. The *Folders* tab shows the
     programs and folder rules as a folder tree. Closing the window puts it in the notification area (tray): click
     the icon to open it, right-click for Refresh and Quit.
   - `--since 14:30` (or `2026-12-04 14:30`, local time) leaves out everything recorded before it: start again
     without stopping the collector.
4. Import the configuration in the Console and try it on a test user first. `report.html` is the read-only copy of
   the exported set, for people without the tool.
5. `arwatcher.exe uninstall` on the clients when the learning period is over.

## Build

`scripts\build.ps1`: builds the viewer frontend (`frontend\`, Angular + `@liquidware/spark-ui` from
`standards\SparkStandards-2.0.0`), then `go vet`, `go test` and `bin\arwatcher.exe` with the version from `VERSION`.
The frontend needs `frontend\node_modules` and the PrimeUI licence key in `frontend\src\app\core\primeui-license.ts`
(gitignored; template in `primeui-license.example.ts`).

Release: `build-release.ps1` (needs Syft, Grype and goversioninfo) builds `dist\ARWatcher-v<VERSION>.zip` with
the SBOM (`legal/bom.cdx.json`), third-party notices and Grype evidence (`audit-evidence/v<VERSION>/`); it stops on a
Critical or High finding, a stale Grype database or uncommitted changes.

Licence: Liquidware Sparks Tool License (`legal/Spark_License.pdf`).
