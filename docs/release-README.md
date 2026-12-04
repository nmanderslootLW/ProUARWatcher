# AR Watcher

Internal - Liquidware only. A Liquidware Sparks Tool: community/field-contributed, not a Liquidware commercial
product, provided AS IS under the Liquidware Sparks Tool License (`Spark_License.pdf`).

AR Watcher records which programs start on Windows clients during a learning period and recommends ProfileUnity
Application Restrictions rules ("deny all, except"), with the reason for each rule, as a configuration the ProfileUnity
Management Console can import. Once Application Restrictions is on, it shows what was blocked and helps tune the set.

Lab and test machines only. Try every rule set on a test user before anyone else gets it.

## Contents

| file | what it is |
|---|---|
| `arwatcher.exe` | collector (Windows service on the clients), recommender and the viewer's server |
| `arwatcher-viewer.exe` | the rule viewer in its own window (needs `arwatcher.exe` next to it and the WebView2 Runtime) |
| `rules-knowledge.example.json` | the public knowledge file the recommender uses when no other is given |
| `arwatcher-lab-codesign.cer` | public part of the lab code-signing certificate (only when the build was signed) |
| `bom.cdx.json`, `THIRD-PARTY-NOTICES.txt` | CycloneDX 1.6 SBOM and the third-party licences |
| `CHANGELOG.md`, `SHA256SUMS.txt`, `INTERNAL.txt` | changes, file hashes, distribution note |

## Use

1. On each lab client, elevated: `arwatcher.exe install --results \\server\share\ARWatcher\results` installs the
   collector as a service and mirrors its recording to `<share>\<computer>\` every 10 minutes.
2. Let users work for the learning period.
3. On the admin machine (no elevation): `arwatcher-viewer.exe \\server\share\ARWatcher\results --name <Name> --out
   <folder>`. Start from the proposal, choose per signer or folder, edit rules, see per program what the set does,
   export the Console configuration, `recommendation.json` and `report.html`. Closing the window keeps the viewer in
   the notification area; *Refresh* reads the recording again and marks what came in.
4. Import the configuration in the Console, try it on a test user, tune with the *Blocked by AR* tab.
5. `arwatcher.exe uninstall` on the clients when the learning period is over.

`arwatcher.exe version` and the viewer's header show the version.
