# Research prompt – widen the AR Watcher to ProfileUnity Portability (prepared 2026-11-27, start next week)

Paste this into a fresh Claude session opened on `C:\ProUARWatcher`. It is research only: no code, no builds, no lab
runs. Keep it lean (Nico watches the token budget): read what is listed, answer the questions, stop.

---

You are researching whether the AR Watcher project (this folder; read `CLAUDE.md`, `ar-watcher-prompt.md` and
`DESIGN.md` first) should grow from "watch program starts, recommend Application Restrictions rules" into a broader
**ProfileUnity watcher** that also recommends **Portability** rules. Nico (2026-11-27): "zou dat niet ook met een
toekomstige ProU watcher kunnen?" – the question came up because nobody has checked yet whether Liquidware's standard
Portability rulesets are complete and correct on Windows 11.

The idea to evaluate: during a learning period the watcher records which **user settings change** (registry under
HKCU, files and folders in the profile – AppData\Roaming, AppData\Local, Documents-adjacent app data), per program,
and compares that with what the deployed Portability rulesets save and restore. Output: (a) settings that change but
no ruleset covers (gaps), (b) ruleset entries that never match anything on this machine (dead weight), (c) rules that
capture far more than needed (bloat, e.g. whole caches), each with the program that owns them and a reason.

## Read (read only)

1. This project: `CLAUDE.md`, `ar-watcher-prompt.md`, `DESIGN.md` (architecture, collector, knowledge file, output).
2. SessionLab (`C:\ProUARLabKit`, read only):
   - `CLAUDE.md` backlog items "Portability (and non-persistent profiles) as a test dimension" and "Windows Options";
   - `docs/reference/console-module-fields.md` and `docs/reference/module-option-coverage.md` (Portability fields, if listed);
   - `client/ar-cases.json`: plans whose `name` mentions Portability, and how a Portability rule is written there (field names only).
   - Findings and lab notes stay out of this project unless marked internal (see CLAUDE.md rules).
3. Liquidware docs and KB on Portability rulesets, filesystem and registry rules, the default/built-in rulesets, and
   the Portability store (use the liquidware-support / search-docs skill; name each page you use, label DOCS).
4. Optional: LiquidwareSparks repos that read or write Portability rulesets (read only, shallow clone to scratch).

## Answer, briefly (one page per question at most)

1. **What a Portability ruleset is** in the Console export: field names, rule types (registry / filesystem), include /
   exclude, variables, how a ruleset is attached to a configuration. Only field names seen in an export or the docs;
   mark anything else UNKNOWN.
2. **What can be observed on a client** with standard Windows means, without a kernel driver: registry change
   notifications / ETW Registry provider, file system changes (USN journal, ETW FileIO, ReadDirectoryChangesW), mapped
   to the process that made them. What needs SYSTEM, what works as the user, what Defender is likely to flag
   (lesson from SessionLab: no screen-recording loops in PowerShell; sign the binary).
3. **How to compare observed changes with rulesets**: matching rules against paths and keys, variable expansion,
   noise to ignore (Windows' own churn: caches, telemetry, Explorer MRU, thumbnails), how to rank gaps.
4. **Fit with the AR Watcher design**: one collector for process starts + setting changes, or two; impact on the
   knowledge file, the report and the "Console-importable output" (a Portability ruleset export – is the import format
   known? Console export of a ruleset needed from Nico).
5. **How SessionLab would validate a recommendation**: a plan per ruleset – set a known value, log off (save), fresh
   profile, log on (restore), check it came back – on 6.9.5 HF5 and 6.9.8. What SessionLab needs for that (a Portability
   store per lab, the ruleset export, a "non-persistent" round option) – list, do not build.
6. **Scope proposal**: name and repo (keep `ProUARWatcher` or rename to a general ProfileUnity watcher), phases (AR
   first as designed, Portability second), and what Nico must provide (a Console export with the standard rulesets,
   which programs to watch first).

7. **Deployment through ProfileUnity itself, as SessionLab does** (Nico, 2026-11-27: "dit zouden we ook kunnen draaien
   als applauncher toch, net als hoe nu de runner het doet"). SessionLab installs its client kit with an Application
   Launcher "LAB bootstrap" (elevated, asynchronous, at every logon) that runs an installer from a share; the installer
   compares SHA-256 per file, copies only what changed, registers scheduled tasks, and does nothing when up to date
   (read `C:\ProUARLabKit\client\Install-LabKit.ps1` and the bootstrap launcher in
   `backend/internal/generator/generator.go`, read only). Work out the same route for the watcher:
   - the launcher fields (from a Console export, never invented) and a filter so it runs only on chosen machines/users;
   - what the collector needs to run as: user, elevated user, or SYSTEM (ETW kernel providers usually need admin) –
     and so whether the launcher starts it directly or installs a scheduled task / service, as SessionLab's installer does;
   - start and stop of the learning period (a date in the configuration, a file on the share, removing the launcher);
   - where results go (a share folder per machine, as SessionLab's results) and how they are collected;
   - clean removal (uninstall step, no leftovers) and what a customer admin sees (descriptions, the launcher in the
     ProfileUnity diagnostics);
   - risks: the installer runs elevated from a share, so the share must not be writable for users; Defender/signing.
   Answer with a short design and the open points; no code.

## Output

Write `docs/research-portability.md` in this folder: the seven answers, each claim labelled (VERIFIED / DOCS / ASSUMED /
UNKNOWN), sources named, and at the end a short list "decisions for Nico" and "what to ask Nico for". No code. No
customer names. Nothing internal outside `rules-knowledge.json`. Then stop and tell Nico in Dutch, in a few lines,
where the file is and the two or three decisions he needs to make.
