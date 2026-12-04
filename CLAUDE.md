# AR Watcher — entry point

Internal Liquidware tool (Go, single exe `arwatcher.exe`): records program starts on Windows clients during a learning
period and recommends ProfileUnity Application Restrictions rules as a Console-importable configuration.

Read first: `ar-watcher-prompt.md` (the brief), then `DESIGN.md` (decisions, formats, open questions).

## Rules

- Chat with Nico in **Dutch**; code, comments, docs and CHANGELOG in **English**.
- **Sparks standards** apply from day one (Nico, 2026-11-26: "hanteer de sparks standaarden"):
  `docs/standards/SE-Project-Review-Checklist_v5.md`, licence `legal/Spark_License.pdf`, CycloneDX 1.6 SBOM, Grype
  with a fresh database (record build date + schema), version visible to the user.
- **Internal knowledge** (lab results not cleared by product management) lives only in `rules-knowledge.json`
  (gitignored), each entry `internal: true` with its SessionLab source. Never in code, comments, tests, docs, commit
  messages or the report's general text. When unsure: treat as internal and ask Nico.
- **SessionLab (`C:\ProUARLabKit`) and LiquidwareSparks repos are read only**: copy code out, never change them, no
  writing git commands or builds there. ARCreator (`LiquidwareSparks/ProUAppRestrictionsCreator`) may be shallow-cloned
  into a scratch folder to read.
- **Lab and test machines only**; never run the collector on Nico's laptop. Tests use temp folders, never a real
  profile path (Controlled folder access).
- No customer names anywhere; examples use Contoso and Northwind. A Console export Nico hands over is reduced to
  Contoso names before it goes into `testdata/`, and is never referred to by its file or configuration name.
- Never store passwords, tokens or command lines (SHA-256 of the command line only).
- No severity assessment of anything found.
- **Never invent a Console field name**: take them from SessionLab's generated configurations (DESIGN.md section 7); stop and ask when one is missing.
- Git: mirrored (`push --mirror`) by `C:\tools\Backup-GitToNas.ps1` to the NAS and to the private GitHub repo
  `nmanderslootLW/ProUARWatcher` (remote `external`, own deploy key via SSH alias `github-arwatcher`), as SessionLab
  is; never public; ask Nico before adding any other remote. Mirror means: never force-push or rewrite history.
- Claims about ProfileUnity behaviour carry a label: VERIFIED / DOCS / ASSUMED / UNKNOWN.

## Status

- 2026-11-26: design prepared (`DESIGN.md`), project files and an internal knowledge draft written. No code, no git
  repository yet. Build starts after Tuesday 2026-12-01.
- 2026-12-01: collector 0.1.2 verified on lab client ManCL695-01, installed and upgraded through a ProfileUnity
  Application Launcher (config "ARWatcher-test", filter user lk-arw1, exe on `\\manpu695-01\config\ARWatcher`): all
  fields filled, 0 dropped, ACL check via SID.
- 2026-12-03: 0.1.4 running on ManCL695-01 (size cap instead of file cap, which had deleted 12-01's recording) and
  mirrored to `\\manpu695-01\config\ARWatcher\results\ManCL695-01\` (status.json, logs, JSON lines): read it there.
  Collection restarted.
- 2026-12-03: `recommend` proof of concept (0.2.0): report, recommendation.json and Console configuration from the lab
  recording; the configuration imports on the lab Console (VERIFIED). Not yet deployed to a test user.
- SessionLab runs on the same lab (Console `manpu695-01`, client `ManCL695-01`, share `\\manpu695-01\config`): a
  SessionLab run on that client ends up in AR Watcher's recording (its probes and stubs), and its deployed test
  configurations share the deployment folder with "ARWatcher-test". SessionLab can later validate a recommendation as
  a test plan (brief, step 3).
- Waiting for Nico: see `DESIGN.md` section 14 and `lab/runbook.html` (local checklist page, gitignored because it names lab hosts).

## Next steps

Follow `DESIGN.md` section 15.
