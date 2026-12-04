# Changelog

All notable changes to AR Watcher. Internal - Liquidware only. Versions follow semantic versioning; `VERSION` is the
single source of truth.

## [Unreleased]

## 0.3.1 - 2026-12-04

### Added
- 2026-12-04, 0.3.1: `--since <time>` for `recommend`, `view` and the viewer window: starts and Application
  Restrictions events before it are left out, so a recording can start again (for example a demo that begins
  without restrictions) without stopping the collector or deleting its files. Accepts `14:30` (today, local time),
  `2026-12-04 14:30` or RFC 3339. The report, the *Recording* tab and `recommendation.json` (`since`,
  `startsSkipped.beforeSince`) show it. The viewer window remembers it with the other arguments.

## 0.3.0 - 2026-12-04

First release build (`build-release.ps1`): zip with both exes, CycloneDX 1.6 SBOM, third-party notices, Grype
evidence in `audit-evidence/v0.3.0/`. Entries below marked 0.1.x and 0.2.0 were lab builds before it.

### Added
- 2026-12-04, 0.3.0: `build-release.ps1` (Sparks checklist v5): npm ci, Spark Standards adherence check, Grype
  database update with an age check, Syft SBOM of both Go modules and the frontend, Grype gate on Critical/High,
  icon and file properties, smoke test, lab code signing when the certificate is present, zip with SHA256SUMS and
  INTERNAL.txt; never includes `rules-knowledge.json`.
- 2026-12-04, 0.3.0: what came in after *Refresh* stands out: the "Since Refresh" line becomes a coloured banner with
  counts and *Show programs* / *Show blocks* buttons, a notification names what came in, the Programs, Folders and
  Blocked by AR tabs say "new", and new or changed rows are highlighted.
- 2026-12-04, 0.3.0: the viewer window has a notification-area (tray) icon: closing the window hides it there (a
  notification says so the first time), a click opens it again, the menu has Open, Refresh and Quit. The
  `arwatcher.exe` it starts runs in a job object and ends with the window, also when the window is stopped with
  `Stop-Process`.
- 2026-12-04, 0.3.0: icon and file properties for `arwatcher.exe` and `arwatcher-viewer.exe` (`assets/arwatcher.ico`:
  the Application Restrictions module icon with binoculars and the Spark logo small, simplified at 16 and 24 px;
  made by `assets/icon/make_icon.py`); the viewer window and its taskbar button show it too.
- 2026-12-04, 0.3.0: viewer tab *Folders*: the recorded programs and the Starts With folder rules in one folder tree
  (idea and tree code from the ProfileUnity Visualizer). Each folder counts what is below it (allowed, blocked with no
  rule, denied, blocked by Application Restrictions), marks its own folder rule, user-writable folders and what is new
  since Refresh; picking a folder lists its programs, the deciding rule and the folder rules that concern it.
- 2026-12-04, 0.3.0: after *Refresh* the viewer shows what came in since: a line "Since Refresh at HH:MM" with the
  number of new programs, extra starts and block events, a *new* tag or "+N starts" / "+N blocked" on the rows, and a
  Programs filter *New since Refresh*.
- 2026-12-04, 0.3.0: *Refresh* in the viewer reads the recording again (for example the results share, mirrored every
  10 minutes) while the window stays open; the rules, the choices and the kept programs stay as they are, every count,
  program and block event is from the newest data.
- 2026-12-04, 0.3.0: choices per signer or folder (Nico: "you can allow 12 paths of Adobe or its hashes, so the
  customer can choose"). For the programs the proposal allows by signature or by folder, the ways to allow them side
  by side: Signed on the signer (1 rule), Starts With on the folders (n), Hash per file (one per version seen), each
  with what it means and, when it does not fit, why. In the viewer's *Choices* tab one click switches a group: the
  chosen way's rules go on, the other ways' rules go off and stay greyed out in the Rules tab and struck through in
  the choice card, so switching back is one click. `recommendation.json` (`choices`) and the report show per group the
  way chosen, the proposal and the alternatives. Rules carry their group (`group`, `choice`) in the saved set.
- 2026-12-04, 0.3.0: tuning once AR is on (DESIGN.md section 17). The viewer has a tab *Blocked by AR*: every program
  ProfileUnity Application Restrictions blocked during the recording (events 5002/5003), linked to its recorded start
  by its path in the event data (no position in the event data is assumed), with what the current rule set does to
  it. Per program: add a rule (the same suggestions as in Programs; Equals or Hash from the event when the start was
  not recorded) or keep it blocked. Kept programs are saved with the rule set (`keepBlocked`) and go to the review
  list as "kept blocked". `recommendation.json` (`blockedByAR`) and the report list the blocked programs. Events for
  an excluded path are left out, as their starts are.

### Changed
- 2026-12-04, 0.3.0: the viewer is the one screen; `report.html` is the read-only copy of a rule set for people without
  the tool (from the viewer's Export, or the proposal from `recommend`). It says which of the two it shows
  (`source` in `recommendation.json`: `proposal` or `viewer`). The viewer now also shows the notes (collapsed, above the
  rules) and a filter for programs the client allows by its own built-in rules, so nothing is only in the report. The
  program list's pager hides when there is one page.
- 2026-12-04, 0.3.0: `arwatcher-viewer.exe` finds its remembered arguments through the Windows known folder for
  local app data instead of `%LOCALAPPDATA%`: a start without arguments from a shell without that variable asked for
  the recording again. The message now names the file it looked for and why it could not use it.

### Added
- 2026-12-03, 0.3.0: rule viewer, `view <files or folders...> --name NAME [--out DIR] [--knowledge FILE]
  [--exclude PREFIX] [--no-open]`. Starts from the proposal; rules can be switched on and off, edited (action, match
  type, value), reordered, deleted and added, also from a program (Signed on its signer, Starts With on its folder,
  Equals, Hash, or a Deny on its path). Every change is computed in Go: the mode, and per program whether it is
  allowed (by which rule or client built-in rule), denied or blocked because no rule applies; warnings for an Allow on
  a place users can write to. A Signed rule only counts for signatures the knowledge accepts (trusted, catalog).
  Save and open the rule set (`arwatcher-ruleset-<NAME>.json`), export `recommendation.json`, `report.html` and the
  Console configuration from the chosen set. Frontend in Angular 22 with PrimeNG and `@liquidware/spark-ui` (Spark
  Standards 2.0.0, vendored in `standards/`), embedded in arwatcher.exe; served on loopback only with a per-start
  token (ticket link, HttpOnly cookie), an action header on changes and CSP `default-src 'self'`.
- 2026-12-03, 0.3.0: `arwatcher-viewer.exe`, the viewer in its own window (Wails, WebView2), own Go module in
  `cmd/desktop` as SessionLab does it: starts `arwatcher.exe view` next to it on a free loopback port, proxies to it
  with the token, stops it when the window closes. Takes the arguments of `view`; without arguments it opens the last
  recording again. Log in `%LOCALAPPDATA%\ARWatcher\logs\viewer.log`. No own window icon yet (needs the file
  properties resource of the release build). `view --listen` accepts loopback addresses only.
- 2026-12-03, 0.2.0: `recommend <files or folders...> --name NAME [--out DIR] [--knowledge FILE] [--exclude PREFIX]`
  (proof of concept). Reads the collector's files (also a results share with one folder per computer), leaves out
  system and service starts and AR Watcher itself, and writes `recommendation.json`, `report.html` and
  `Configuration-ARWatcher-<NAME>.json`. Rules follow the order of preference in DESIGN.md section 6: Signed on a
  trusted signer, Starts With on a folder users cannot write to (the product folder under Program Files), the fixed
  Allow and Deny rules from the knowledge file; programs in places users can write to go to a review list with a rule
  that could be added for that one program. When several fixed rules match, the match ranking from the knowledge file
  decides. Knowledge loading refuses unknown effect kinds and carries the internal marking into every rule.
  The Console configuration is built on a reference envelope taken from SessionLab's generated configurations
  (`internal/export/reference.json`), with no configuration filter. Ordered JSON copied from SessionLab. Not built
  yet: `--redact`, the elevated-session list, the Visualizer-style rule overlap view.

### Fixed
- 2026-12-02, 0.1.4: the data folder is capped by total size (`--max-total-mb`, default 2048) instead of by number of
  files. Every service start opens a new file, so on a client that restarted often the cap of 8 files deleted the
  collection of the day before within hours. `--keep` is still accepted and ignored, so older service arguments keep
  working until `install` replaces them.

### Changed
- 2026-12-02, 0.1.3: `--results <share>` mirrors the JSON-lines files, `arwatcher.log`, `install.log` and a
  `status.json` (version, running, counters, last start) to `<share>\<computer>\` every 10 minutes and at stop, so the
  collection can be followed without logging on to the client. The service writes as the computer account. `install`
  updates the service arguments when they change (for example when `--results` is added to the launcher).
- 2026-12-01: `install` is idempotent so a ProfileUnity Application Launcher can run it at every logon: same exe
  running -> nothing to do; another exe -> stop, replace, start; every run logged with the account it ran as in
  `C:\ProgramData\ARWatcher\install.log`. Version 0.1.1.
- 2026-12-01, 0.1.2: version info falls back to the usual code pages when the translation table does not match
  (packaged apps such as Notepad gave an empty `ver`); the ACL token fallback never uses an elevated token (it would
  make every folder look writable).

### Added
- 2026-12-01: collector (first build, not yet run on a lab client): `install`, `uninstall`, `status`,
  `collect --console`, `version`. Own ETW consumer for Microsoft-Windows-Kernel-Process (no CGO) with the user SID per
  start; parent image, command-line hash, SHA-256, catalog and embedded signatures, version info, path class,
  user-writability per user (Authz from the SID, falling back to the started process's token), ProfileUnity AR events
  5002-5004; JSON lines with rotation and a file cap in `C:\ProgramData\ARWatcher\data` (SYSTEM and Administrators
  only). Unit tests for payload parsing, structure layout, path classes, ACL check and rotation.
- Signer code adapted from ProUAppRestrictionsCreator v1.0.12; AR event reader copied from SessionLab.
- 2026-11-26: design draft (`DESIGN.md`), Sparks licence, app icon and review checklist v5, example knowledge file
  (`rules-knowledge.example.json`). No code yet; build starts after 2026-12-01.
