# AR Watcher

Internal - Liquidware only.

AR Watcher records which programs start on Windows clients during a learning period and recommends ProfileUnity
Application Restrictions rules for "deny all, except" mode, with the reason for each rule, as a configuration the
ProfileUnity Management Console can import.

**Status:** design stage (see `DESIGN.md`). Nothing to install yet.

Planned use (v1):

1. On each lab client, elevated: `arwatcher.exe install` (Windows service under LocalSystem).
2. Let users work for the learning period.
3. Copy the files from `C:\ProgramData\ARWatcher\data\` to the admin machine; `arwatcher.exe uninstall`.
4. `arwatcher.exe recommend <files> --name <Name>` → `recommendation.json`, `report.html`,
   `Configuration-ARWatcher-<Name>.json`.
5. Review the report, then import the configuration in the Console on a test user first.

Licence: Liquidware Sparks Tool License (`legal/Spark_License.pdf`). SBOM and third-party notices are added with the
first build.
