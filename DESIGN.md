# AR Watcher — design (draft for the start after 2026-12-01)

Internal - Liquidware only. Status: design prepared 2026-11-26, no code yet. Built to the Liquidware Sparks standards
(checklist v5, `docs/standards/SE-Project-Review-Checklist_v5.md`).

Source brief: `ar-watcher-prompt.md`. This document turns it into decisions, formats and open questions. Claims about
ProfileUnity behaviour carry a label: **VERIFIED** (lab run or measurement named), **DOCS** (docs page named),
**ASSUMED**, **UNKNOWN**. Lab knowledge not cleared by product management is not in this file; it lives only in the
gitignored `rules-knowledge.json`.

## 1. Goal and scope of v1

An admin runs AR Watcher on one or more Windows clients during a learning period. It records every program start and
then proposes Application Restriction (AR) rules for "deny all, except" mode, with a reason per rule, as a configuration
the ProfileUnity Management Console can import.

| In v1 | Not in v1 |
|---|---|
| `collect` (Windows service, LocalSystem), `install` / `uninstall` / `status` of that service | `view` (viewer UI) |
| `recommend` (merge files of several clients → JSON, HTML report, Console configuration) | direct import / deploy through the Console API |
| `rules-knowledge.json` driving preferences and special cases | rule Filters (per group/user); every proposed rule has no filter |
| `--redact` on `recommend` | Privilege Elevation rules |
| `version` / `--version` (Sparks §6) | automatic roll-out to clients, central collection share |
| | live tail / dashboard of the collector |

**Viewer (Nico, 2026-12-03):** the report is the basis of a viewer in which the admin chooses and composes the Allow
and Deny rules, in Go like the other tools, under the Sparks standards. Waiting for the Sparks standards Nico supplies
before the viewer is designed and built.

## 2. Command line

```
arwatcher.exe install   [--out C:\ProgramData\ARWatcher] [--max-mb 50] [--max-total-mb 2048] [--results SHARE]   (elevated)
arwatcher.exe uninstall                                                             (elevated; keeps the data)
arwatcher.exe status                                                                (service state, files, counts)
arwatcher.exe collect   [--console]                     (the service entry point; --console = foreground for a test)
arwatcher.exe recommend <files or folders...> --name <Name> [--out <dir>] [--knowledge rules-knowledge.json] [--redact]
arwatcher.exe version | --version
```

Every run writes its version in the first log line and in every output file (Sparks §6). One source of truth: `VERSION`,
injected with `-ldflags -X`, and in the exe's file properties (goversioninfo, as SessionLab does).

## 3. Go layout

Go **1.26.5** pinned in `go.mod` (same release as SessionLab, so `-trimpath` builds are reproducible). No CGO.
Dependencies kept to `golang.org/x/sys` (pin the version SessionLab uses, v0.49.0, then check with Grype).

```
cmd/arwatcher/              main, sub-commands, service wiring (x/sys/windows/svc)
internal/version/           version string (ldflags)
internal/etw/               minimal real-time ETW consumer: StartTrace / EnableTraceEx2 / OpenTrace / ProcessTrace via
                            x/sys/windows + syscall.NewCallback; no CGO
internal/wmifallback/       Win32_ProcessStartTrace through COM (only when ETW cannot start; logged as such)
internal/proctrack/         pid+sequence → image map (snapshot at start + start/stop events), parent lookup
internal/enrich/            worker pool: hash, signature, version info, path class; cache per (path, size, mtime)
internal/sig/               SHA-256, Authenticode embedded + catalog (WinVerifyTrust, CryptCATAdmin*), signer CN
                            exactly as written, chain trusted y/n, catalog y/n
internal/pathclass/         classes (section 5), ACL check, NT device path → DOS path, UNC / mapped drive / FlexApp
internal/arevents/          ProfileUnity AR events 5002/5003/5004 (copied from SessionLab internal/evtlog)
internal/store/             JSON-lines writer with size rotation; reader for recommend
internal/knowledge/         loads and validates rules-knowledge.json (schema in section 8)
internal/recommend/         grouping, rule proposal, review list, rule ordering
internal/export/            Console configuration envelope (approach of SessionLab internal/generator; ojson copied)
internal/ojson/             ordered JSON (copied from SessionLab)
internal/report/            report.html via html/template, inline CSS, no external references (Sparks §3)
internal/redact/            user names and profile part of paths → stable pseudonyms (user01, …)
testdata/                   Contoso / Northwind fixtures, golden files
```

## 4. Collector

### 4.1 Source of process starts (checked 2026-11-26 against the provider manifest on Windows 11)

Provider **Microsoft-Windows-Kernel-Process** `{22FB2CD6-0E7B-422B-A0C7-2FAD1FD0E716}`, keyword
`WINEVENT_KEYWORD_PROCESS` (0x10), event **1 ProcessStart** (versions 0–4) and event **2 ProcessStop**.
Fields of event 1 v4: `ProcessID, ProcessSequenceNumber, CreateTime, ParentProcessID, ParentProcessSequenceNumber,
SessionID, Flags, ProcessTokenElevationType, ProcessTokenIsElevated, MandatoryLabel (SID), ImageName, ImageChecksum,
TimeDateStamp, PackageFullName, PackageRelativeAppId, SecurityMitigations`.

Consequences:
- **No user SID in the payload.** Enable the provider with `EVENT_ENABLE_PROPERTY_SID` (extended data item
  `EVENT_HEADER_EXT_TYPE_SID`) to get the token's user SID per event. Name via `LookupAccountSid`, cached.
- **No command line in the payload.** Best effort: read it from the live process (`NtQueryInformationProcess`
  `ProcessCommandLineInformation`), hash it (SHA-256) immediately and drop the text. Short-lived processes: field
  empty, `cmdlineHash: null`. Never written as text anywhere.
- **ImageName is an NT path** (`\Device\HarddiskVolume3\...`, `\Device\Mup\server\share\...`). Map with
  `QueryDosDevice`; `\Device\Mup\` gives the UNC directly.
- **Parent image** from the tracker keyed on (pid, sequence number), seeded by a process snapshot at service start.
- Elevation type and integrity level are recorded (useful for the report; AR behaviour in elevated sessions is not
  assumed).
- Library choice: `github.com/bi-zone/etw` needs CGO, so an own small consumer (about 300 lines) is planned. ETW
  callback only queues (pid, seq, time, sid, image, parent); all work happens in the enrich workers.
- Fallback: WMI `Win32_ProcessStartTrace` only when the ETW session cannot be started; the file header and the log say
  `source: "wmi"` and why.

### 4.2 Record format (JSON lines, UTF-8 without BOM, one object per line)

File `arw-<HOST>-<yyyymmddThhmmssZ>.jsonl` in `C:\ProgramData\ARWatcher\data\` (ACL: SYSTEM + Administrators only).
Rotation at `--max-mb` (default 50) and at every service start; all files together are capped at `--max-total-mb`
(default 2048), the oldest is deleted only when that cap is hit and that is logged. (Until 0.1.3 the cap was 8 files:
in the lab, frequent restarts made small files and the cap deleted the learning period within hours.)

```jsonc
{"t":"header","schema":1,"tool":"AR Watcher","version":"0.1.0","host":"CONTOSO-CL01","os":"10.0.26100",
 "source":"etw","started":"2026-12-02T08:00:00Z","prouClient":"6.9.5.9783"}
{"t":"start","time":"2026-12-02T08:01:02.123Z","sid":"S-1-5-21-…-1104","user":"CONTOSO\\jdoe","session":2,
 "pid":4321,"image":"C:\\Program Files\\Contoso\\Ledger\\ledger.exe","imageNt":"\\Device\\HarddiskVolume3\\…",
 "unc":null,"drive":null,"parentImage":"C:\\Windows\\explorer.exe","cmdlineHash":"sha256:…",
 "sha256":"…","size":123456,"mtime":"2026-10-01T10:00:00Z",
 "sig":{"signed":true,"kind":"embedded","signerCN":"Contoso Ltd","trusted":true,"thumbprint":"…"},
 "ver":{"company":"Contoso Ltd","product":"Contoso Ledger","fileVersion":"4.2.0.1","originalName":"ledger.exe"},
 "class":"programfiles","userWritable":false,"elevation":"limited","integrity":"medium"}
{"t":"arEvent","time":"…","id":5002,"user":"…","image":"…","raw":"<message text>"}
{"t":"note","time":"…","msg":"enrich queue full, 12 starts without hash"}
```

`kind` is `embedded`, `catalog` or `none`. `signerCN` is the subject CN exactly as in the certificate.

### 4.3 Overhead

Event-driven only, no process-list polling. Hash and signature are computed once per (path, size, mtime); queue bounded
(drop enrichment, never the start record, when full, and note it). Target: < 1 % CPU on an idle desktop, measured on
the lab client during step 2.

## 5. Path classes

Built 2026-12-01 with these changes to the draft below: `temp` is checked before `windows` and `profile` (both temp
folders live inside them); user-writability is recorded as `dirWritable` (FILE_ADD_FILE on the image's folder) and
`fileWritable` (FILE_WRITE_DATA on the exe), `userWritable` = either, instead of walking the parents (a writable root
such as C:\ would mark everything); when Authz cannot resolve a domain user from the SID (no domain controller), the
context comes from the started process's token (`aclMethod: token`). Mapped drive letters are not resolved yet (ETW
reports network paths as UNC). The WMI fallback is not built yet.

Decided per start, in this order (first match wins):

1. `flexapp`: under `C:\F\` (6.9.5 and later) or `C:\FADIA-T\` (older clients); full path kept as seen.
2. `network`: UNC path (also `\Device\Mup\…`); `mapped`: a drive letter whose root is a network connection — both
   the letter path and the resolved UNC are recorded.
3. `windows`: under `%windir%`.
4. `programfiles`: under `%ProgramFiles%`, `%ProgramFiles(x86)%` (also `%ProgramW6432%`).
5. `profile`: under the starting user's profile path (from the ProfileList key of the SID), AppData included.
6. `temp`: under the user's or the system temp folder.
7. `programdata`: under `%ProgramData%`.
8. `other`.

Separately from the class, **`userWritable`** (bool) is decided by an ACL check, not by the folder name:
`AuthzInitializeContextFromSid` for the user's SID (groups resolved by Windows) + `AuthzAccessCheck` for
`FILE_ADD_FILE | FILE_WRITE_DATA` on the image's folder and every parent up to the volume root (a writable parent lets
the user replace the folder). Cached per (SID, folder). Falls back to the live process token
(`OpenProcessToken` + `AccessCheck`) when Authz cannot resolve the user (offline domain); the record says which.
Path class `userwritable` in the brief = any start with `userWritable: true` outside `profile`/`temp`.

## 6. Recommender

Built 2026-12-03 as a proof of concept (0.2.0), with these choices: programs are grouped per path (UNC when known);
a program whose file could not be read goes to review; fixed rules (knowledge Allow and Deny rules, the client's
built-in rules) are matched first and the one with the highest precedence decides (match ranking from the knowledge
file, then the longer value, then Deny); a signed program in a user-writable place gets no rule but a suggested Signed
rule in the review list, an unsigned one a suggested Hash rule. The Starts With folder is the product folder under
Program Files (one level deeper under WindowsApps and Common Files), else the program's own folder; never a drive root,
Program Files or Windows as a whole. Not built yet: `--redact`, the separate list of elevated starts.

Input: one or more `.jsonl` files or folders. Merge, dedupe per (host, pid, seq), ignore SYSTEM / service sessions
(session 0) by default (`--include-session0` to keep them), group by (signer CN, folder, hash).

Order of preference (from the brief; every rule's reason says which step chose it):

1. **Signed** (match 5) on the exact signer CN, when the chain is trusted and the program is not in a user-writable
   folder. One rule per signer covers all its programs.
2. **Starts With** (match 3) on a folder users cannot write to, for unsigned programs or folders with several signers.
   Never Starts With on `%windir%` as a whole.
3. **Hash** (match 2) for an unsigned program that has to run from a user-writable place; reason warns that a new
   version needs a new hash.
4. Never an Allow on a `userwritable`, `profile`, `temp` or `programdata` folder as such; those starts go to *review*
   with the reason.
5. Network: rules on the UNC path, never on the drive letter; the report shows the mapping.
6. The Deny rules for user-writable folders under `%windir%` from the brief: Starts With `C:\Windows\Temp\`,
   `C:\Windows\Tasks\`, `C:\Windows\System32\Tasks\`, `C:\Windows\SysWOW64\Tasks\`,
   `C:\Windows\System32\Microsoft\Crypto\RSA\MachineKeys\`.
7. Rule order: the list starts with an Allow, because the first rule that applies to a user sets the mode (VERIFIED,
   6.9.5.9783, cleared for use). The report says so.

Everything beyond these steps (rankings between match types, how Signed compares, client built-in rules, catalog
signatures, extra lockdown rules) comes from `rules-knowledge.json`, not from code. Code only knows effect *kinds*
(section 8); a rule or reason that rests on an entry with `internal: true` is marked **Internal - Liquidware only** in
`recommendation.json` and in the report.

Programs **not** covered by any rule are listed under *review* with count, users, hosts, first/last seen.

AR Watcher's own exe is excluded from the recommendation and named in the report (it is not meant to stay installed).

### 6.1 recommendation.json

```jsonc
{"tool":"AR Watcher","version":"0.1.0","generated":"…Z","knowledgeVersion":"…","inputs":[{"file":"…","host":"…","source":"etw","from":"…","to":"…"}],
 "rules":[{"seq":1,"action":0,"match":5,"value":"Contoso Ltd","description":"ARW: Signed Contoso Ltd (3 programs, trusted, not user-writable)",
   "reason":"…","step":"signed","knowledge":["…entry ids…"],"internal":false,
   "covers":{"starts":412,"programs":["…"],"users":["…"],"hosts":["…"],"firstSeen":"…","lastSeen":"…"}}],
 "review":[{"image":"…","class":"profile","userWritable":true,"reason":"…","starts":7,"users":["…"],"firstSeen":"…","lastSeen":"…"}],
 "notes":["…"]}
```

### 6.2 report.html

Single file, inline CSS, no script from outside, no fonts or images from outside (Sparks §3); Spark colours as CSS
tokens. Sections: header (tool, version, "Internal - Liquidware only", inputs, period), how to read it (rule order and
the mode), proposed rules with reasons, review list, AR events seen during the period (5002/5003/5004), notes. No
severity assessment of anything found. Dates shown in ISO 8601 UTC (Sparks §2).

## 7. Console export

`Configuration-ARWatcher-<Name>.json`: a full configuration export envelope (`DateExported`, `ProuVersion`,
`Configurations: [ … ]`, `Filters`, `PortabilityRulesets`, `Templates`, and whatever else the reference export has),
holding one configuration named `ARWatcher-<Name>` with only `ApplicationRestrictions` filled.

- Field names and every other field of the envelope, the configuration and an AR item are copied from **SessionLab's
  generated configurations** (Nico, 2026-12-03: the logic is in the Visualizer and SessionLab; no separate Console
  export needed). Source: `C:\ProUARLabKit\backend\internal\generator\testdata\golden\Configuration-LabKit-*.json`,
  configuration export envelopes on 6.9.5.9783 that were imported into the Console and deployed in lab runs (VERIFIED).
  Copied once, read only, reduced to Contoso names (all modules empty, no filters), as
  `internal/export/reference.json` (embedded in the exe) and `testdata/console-reference.json`.
  No field name is invented; a missing field stops the build of the export with an error.
- AR item: `Action, Match, Value, HideApplication, ProgramsAndFeaturesName, Filter, FilterId, Description, Disabled,
  Sequence` (SessionLab generator; the Visualizer datamodel audit documents the same set). `Sequence` is 1-based and
  renumbered over the list. All six match types are exercised by SessionLab's AR cases; Signed takes the certificate
  name in `Value`, not a path (DOCS).
- Enums (VERIFIED, 6.9.5): match `0` Contains, `1` Equals, `2` Hash, `3` Starts With, `4` Ends With, `5` Signed;
  action `0` Allow, `1` Deny.
- Every description starts with `ARW:` + the short reason. Ids: new random 24-hex ids per item and configuration
  (format to copy from the reference export).
- Import VERIFIED 2026-12-03: `Configuration-ARWatcher-Lab01.json` from 0.2.0 (17 rules, no configuration filter)
  imported on the lab Console `manpu695-01` (Nico). Deploying it is not yet tested.
- A Console import adds a configuration and never replaces one (VERIFIED in SessionLab, 2026-11-16): the README says
  to delete an older `ARWatcher-` copy first.
- Written with ordered JSON (ojson) so the file diffs cleanly against the reference export.

## 8. rules-knowledge.json

Gitignored. Shipped as `rules-knowledge.example.json` holding only what the brief states. The internal version is
filled from SessionLab by Nico's decision and stays on Nico's machine and lab.

```jsonc
{"schema":1,"knowledgeVersion":"2026-11-26.1",
 "entries":[{"id":"deny.windows-temp","label":"VERIFIED|DOCS|ASSUMED|UNKNOWN","internal":false,
   "source":"where it comes from (lab run, docs page, brief)","statement":"plain sentence",
   "effect":{"kind":"denyRule","match":3,"value":"C:\\Windows\\Temp\\","reason":"writable by users"}}]}
```

Effect kinds the code understands (unknown kinds: refused at load, so a typo never silently changes advice):

| kind | fields | used for |
|---|---|---|
| `denyRule` | match, value, reason, position (`afterAllows` default) | fixed Deny rules |
| `allowRule` | match, value, reason | fixed Allow rules a lockdown needs |
| `matchRanking` | order: [match ids], tieBreak | how the report explains overlaps |
| `signedMatch` | compare (`exactCN`/…), requireTrusted, catalogAccepted (true/false/null) | whether step 1 may use a signer |
| `pathResolution` | mappedDrive (`unc`/`letter`), variablesExpanded, wildcard rules | step 5, value writing |
| `builtInRule` | action, match, value | rules the client adds itself; shown in the report |
| `neverAllowClass` | class | step 4 |
| `note` | text, appliesTo | extra text in the report |
| `record` | none | a finding kept with its label and source (for example a lab result that shapes the design); no effect on rules or text |

Optional top-level `include` (list of knowledge files loaded first, e.g. the example file) and per-entry `reviewed`
(bool; an internal entry with `reviewed: false` is loaded but the report lists it under "knowledge not yet reviewed").

`internal: true` → every rule and reason that used the entry is marked "Internal - Liquidware only"; the general text
of the report never quotes the entry. Loading prints the counts per label.

## 9. Redaction (`recommend --redact`)

User names → `user01…` (stable within one run), SIDs → `S-…-userNN`, `C:\Users\<name>\` → `C:\Users\<user01>\`,
host names → `host01…`. Applied to all three outputs. Rule values stay exact except the profile part (a Hash rule is
unaffected). The report header says the output is redacted.

## 10. Privacy and security

- Never stored: passwords, tokens, command lines (only SHA-256). Event 5002/5003 message text is kept as is (it holds
  the user and path, same as the start records).
- Data folder ACL: SYSTEM + Administrators. No network use at all in v1 (Sparks §3: no outbound references).
- Lab and test machines only until Nico says otherwise; never on Nico's laptop. Tests use temp folders only, never a
  real user profile path (Controlled folder access on Nico's laptop).
- No customer names anywhere; fixtures use Contoso and Northwind.

## 11. Sparks standards mapping (checklist v5)

| § | How |
|---|---|
| 1 Encoding | UTF-8 everywhere, explicit; paths via UTF-16 Windows APIs; test fixture with 日本語 / Данные / Ångström paths |
| 2 Regional | ISO 8601 UTC in all files and the report; test under de-DE / ja-JP and a non-UTC zone |
| 3 External refs | none; report fully inline; test greps the outputs for `http` |
| 4 SBOM | CycloneDX 1.6 JSON via Syft (`legal/bom.cdx.json`), THIRD-PARTY-NOTICES.txt |
| 5 Grype | `grype db update` + record DB build date and schema before every scan (`evidence/`) |
| 6 Version | `VERSION` → ldflags + file properties; `--version`, log header, every output file |
| 7 Licence + SBOM | `legal/Spark_License.pdf` (copied from SessionLab) + `bom.cdx.json` + notices side by side in the zip |
| 9 Evidence | `build-release.ps1` writes `evidence/` (vet, test, version check, SBOM validation, Grype) |
| 13 What exists | see section 13 below |
| 14 Where it is | `CLAUDE.md` "Next steps" kept current |

Build: `scripts/build.ps1` (dev) and `build-release.ps1` (release), adapted from SessionLab's.

## 12. Tests

- `pathclass`: temp folder with ACLs set by the test (a folder the current user can write to, one only Administrators
  can) → `userWritable`; NT path mapping; UNC, FlexApp and profile detection with injected roots.
- `sig`: test exe signed in the test with a throw-away self-signed certificate (untrusted chain) + an unsigned copy;
  a system file for the catalog path.
- `recommend`: Contoso / Northwind fixtures (`testdata/*.jsonl`) → expected `recommendation.json`.
- `export`: golden file from the reference Console export.
- `knowledge`: schema, unknown kinds refused, internal marking carried through.
- `store`: rotation and cap.
- `go vet ./...` and `go test ./...` clean.

## 13. What already exists (Sparks §13)

| Project | Overlap | Position |
|---|---|---|
| `LiquidwareSparks/ProUAppRestrictionsCreator` (ARCreator) | builds AR rules from ProfileUnity logs, drive scans and shortcut exports; writes a 6.9.5 envelope | different input (ProfileUnity's own logs, not observed starts); **decision needed from Nico** |
| `C:\AppRestrictionRulebuilder` | ProfileUnity logs → AR rules, research stage | same; decision with the one above |
| SessionLab (`C:\ProUARLabKit`) | export writer, event reader, ordered JSON, Sparks build | read only; code copied, never changed |

### 13.1 ARCreator in detail (read 2026-11-26, v1.0.12, shallow clone in a scratch folder, read only)

Go 1.26.7 + `lxn/walk` GUI, single exe, runs as a normal user, Sparks standards (checklist v5, SBOM, licence).
Sources: drive scan, CSV (`ExeName; FullPath; Signer; Hash; SignatureStatus`), ProfileUnity client logs
(`application_restriction.log`, `lwl_userapp_service.log` → Blocked / Allowed / Seen), Console Shortcuts export.
Rule priority (reorderable): Signer (Signed) → full path (Equals, Contains with `*`) → exe name (Ends With
`\name.exe`) → Hash. Options: version numbers in folder names → `*`; paths written as `%programfiles%`, `%windir%` ….
Export: merge into a loaded Console module export (append / replace, lossless, ordered JSON) or a standalone
"module file" with a built-in 6.9.5.9750 configuration object (74 keys).

What AR Watcher does that ARCreator does not: it observes what actually starts, per user, over a period (not what is
on disk or in the logs); decides user-writability by ACL per user; never proposes a path rule for a writable folder;
explains each rule; merges several clients; reads AR events 5002–5004.

What AR Watcher can reuse (Sparks repo, read only; copy with attribution in a comment):

| ARCreator file | Use |
|---|---|
| `authenticode_windows.go` | signer lookup identical to `Get-AuthenticodeSignature` (catalog first, then embedded; PowerShell status names; no revocation check; x/sys only, no CGO; verified 336/336 against PS 7.6 by its author). Starting point for `internal/sig`. Whether AR's Signed match uses the catalog signer is a separate question, answered by a knowledge entry, not by this code |
| `jsonorder.go` | ordered JSON with literal numbers (alternative to SessionLab's ojson; pick one) |
| `envelope.go` | a second known-good import shape: the *module* export (`Version`, `Permissions`, `Revisions`, …) instead of the *configuration* export envelope (`DateExported`, `ProuVersion`, `Configurations`, …) the brief asks for. AR Watcher writes the configuration envelope; the reference export decides the fields |
| `rules.go` version → `*` and `%var%` writing | ideas for a later option; off in v1 (a wildcard widens a rule) |

Integration option instead of a third generator: AR Watcher writes an extra `arcreator.csv` in ARCreator's CSV layout,
so an admin can also take the observed list into ARCreator. Cheap (one writer), no shared code.

Noted in passing: ARCreator's `encoding.go` marks Deny 1, Hash 2, Starts With 3, Ends With 4 as *inferred*; SessionLab
has them VERIFIED on 6.9.5.9783 (cleared for use). Worth passing to its maintainer — Nico's call.

## 14. Open questions (needed before or at the start)

1. ~~Console reference export~~: answered 2026-12-03, the fields come from SessionLab's generated configurations
   (section 7).
2. ~~Code-signing certificate~~: answered 2026-12-04, an own self-signed lab certificate for AR Watcher only (not
   SessionLab's, so a Signed rule on SessionLab's certificate does not allow AR Watcher too). Made with the release
   build. Was: SessionLab signs with its self-signed lab certificate
   (`CN=SessionLab Lab Code Signing (Internal - Liquidware only)`); same certificate, a new one for AR Watcher, or a
   company certificate? Note: if AR Watcher is signed with the SessionLab lab certificate, a SessionLab plan with a
   Signed rule on that CN would also allow AR Watcher.
3. **Test clients**: may AR Watcher use the SessionLab client `MANCL695-01` / Console `manpu695-01`, or own VMs?
   Collecting on a client that runs SessionLab plans would record the lab's probes.
4. ~~Overlap~~: answered 2026-12-04, AR Watcher does the tuning once AR is on (section 17, a *Blocked by AR* tab);
   ARCreator stays the tool for clients where no collector may be installed; no `arcreator.csv` for now. Was: overlap
   with ProUAppRestrictionsCreator / AppRestrictionRulebuilder (section 13): build AR Watcher as its
   own tool, and/or add the `arcreator.csv` output? Since 2026-12-03 also: does AR Watcher take on tuning after AR is
   on (section 17), leaving ARCreator for clients without a collector?
5. **Git**: may a local repository be created in `C:\ProUARWatcher` (no remote)?
6. ~~Internal knowledge~~: answered 2026-12-04, Nico reviewed all entries on a local checklist page
   (`lab/knowledge-review.html`, gitignored): all may be used, none cleared by product management, so every rule
   resting on them keeps its Internal mark. Was: a draft `rules-knowledge.json` has been prepared from SessionLab (gitignored); Nico to
   review which entries may be used.

## 15. Plan after the start

1. `git init`, `go.mod`, skeleton, `version`, build script with Sparks steps.
2. `pathclass` + `sig` + `store` with tests.
3. ETW consumer + service; foreground test (`collect --console`) on the lab client.
4. `recommend` + `knowledge` + `report` + `export` (field source: section 7).
5. One day of collection on one lab client; report to Nico.
6. Import the configuration in the lab Console on a test user; check everyday work; optionally a SessionLab plan.
7. README (install, collect, recommend, import) and CHANGELOG kept current throughout.
8. Phase 3, tuning on AR events (section 17): first the two lab questions, then the *Blocked by AR* tab.

## 16. Viewer (2026-12-03)

Nico: the report is a good basis; the admin should choose and compose the Allow and Deny rules in a viewer, in Go
like the other tools, under the Sparks standards.

**Standard.** Spark Standards 2.0.0 (copied from SessionLab into `standards/SparkStandards-2.0.0`, unchanged; the
licence PDF in it is byte-identical to `legal/Spark_License.pdf`): every Sparks tool with a UI is Go + Angular + Wails
and uses `@liquidware/spark-ui` (PrimeNG preset, tokens, vendored Inter font, adherence lint: no raw hex, no raw px,
no other fonts). Same versions as SessionLab: Angular 22.2, PrimeNG 22.0, @primeuix/themes 3.0, TypeScript 6.0.
PrimeUI licence key as in SessionLab: a gitignored `primeui-license.ts`; the built `dist/` is never committed.

**Parts.**

| part | what |
|---|---|
| `arwatcher.exe view <inputs> --name N [--knowledge F] [--exclude P] [--out D]` | reads the recording once, serves the API and the embedded frontend on `127.0.0.1:<free port>`; opens the default browser with a one-time ticket link when started on its own |
| `frontend/` | Angular app, built into `internal/web/dist` and embedded in arwatcher.exe |
| `cmd/desktop/` (own Go module) | `ARWatcher-Viewer.exe`: a Wails window that starts `arwatcher.exe view` as a child and proxies to it, as SessionLab's labkit-desktop does. Wails never reaches arwatcher.exe, which is the collector on the clients |

**Security** (as SessionLab): API only on loopback, Host header must be the loopback address, a per-start token
(header from the desktop window, HttpOnly SameSite=Strict cookie from a one-time ticket in a browser tab), changing
calls need `X-ARW-Action: 1`, CSP `default-src 'self'`. No network use beyond loopback; the viewer only reads the
inputs and writes into `--out`.

**What the admin does.**

1. Starts from the proposal (`recommend` logic, same knowledge file).
2. Rules: switch each rule on or off, change action, match type and value, move it up or down, delete it, add one.
3. Programs: every program in the recording with what the current rule set does to it (*allowed* by rule n or a
   client built-in rule, *denied* by rule n, *blocked* because no rule applies in deny-all mode) and the rules that
   match it; from a program, add a rule (Signed on its signer, Hash, Equals, Starts With on its folder).
4. The outcome is computed in Go on every change (one implementation, shared with `recommend`): mode from the first
   rule, the deciding rule by the match ranking from the knowledge file, then the longer value, then Deny.
5. Save the rule set as `arwatcher-ruleset-<name>.json` in `--out` and open it again later (also on a newer
   recording); export writes `recommendation.json`, `report.html` and the Console configuration from the chosen set.

Rules resting on internal knowledge keep their Internal mark in the viewer and the outputs.

Nico, 2026-12-04: the report may become part of the viewer. So the viewer is the one screen, and everything the report
shows is also in the viewer (notes; programs allowed by the client's built-in rules as a filter). `report.html` stays
as the read-only copy of a rule set for people without the tool and as a record next to the imported configuration;
it is written by the viewer's Export (the chosen set) and by `recommend` (the proposal), and says which.

Built 2026-12-03 (0.3.0): all of the above, `arwatcher-viewer.exe` included. Choices: the window takes the arguments
of `view` and remembers the last ones (no folder picker yet); adding a rule from a program uses a dropdown per row
(PrimeNG's popup menu did not render its items in the zoneless app); an Allow added from a program goes after the
last Allow, so the list keeps starting with an Allow. Not yet: window icon and file properties (release build), the
adherence lint run over the frontend, SBOM and Grype for the npm and Wails dependencies.

## 17. Tuning once AR is on (draft 2026-12-03, not built)

Nico: once Application Restrictions is active, what it blocks is logged in the event log; that is where ARCreator
seemed to come in. Proposal below; the choice between the two tools is open decision 4 (section 14).

**Life cycle.**

| phase | AR on the client | input | AR Watcher |
|---|---|---|---|
| 1. learn | off (or a set that does not block) | process starts | collector + `recommend` / viewer (built) |
| 2. enforce | the chosen set, on test users first | — | Console import (VERIFIED in the lab) |
| 3. tune | on | AR events 5002/5003 + process starts | viewer with the active set loaded (this section) |

Event IDs (VERIFIED, 6.9.5.9783, source "Liquidware Application Restriction"): 5002 blocked in allow-list mode
("deny all, except"), 5003 blocked in deny-list mode, 5004 policy loaded. The collector already reads them and
mirrors them to the results share; the report lists them. Nothing more is collected for phase 3.

**Why in AR Watcher.** A 5002/5003 event alone gives little more than the user and the path. The choice of rule
(Signed, Starts With, Hash, Equals) depends on the signer, the hash and whether the user can write to the folder:
the collector records those for every start it sees. The viewer already computes per program what a rule set does,
so a blocked program and the rule that would allow it are one step apart, with the same warnings (Allow on a place
users can write to, a whole system folder). ARCreator works from ProfileUnity's logs, drive scans and shortcut
exports (section 13.1) and does not see the start itself; it stays the tool where no collector may be installed.
To avoid a third rule generator, AR Watcher could also write `arcreator.csv` (section 13.1).

**What the admin does (phase 3).**

1. Opens the recording since AR went on, with the active rule set: a saved `arwatcher-ruleset-<name>.json`, or the
   AR module of a Console configuration export (read with the field names of section 7, reduced to Contoso names if
   it goes into `testdata/`).
2. A tab *Blocked by AR*: every program with 5002/5003 events, users, count, first and last time, the start record
   when there is one, and what the loaded set would do to it now (a check that the loaded set is the one the client
   had: 5004 time against the configuration's date).
3. Per blocked program: add a rule from the same suggestions as today, or mark it *keep blocked* (stored in the rule
   set file, so it does not come back on the next recording).
4. Export as today: the changed set as Console configuration, with the added rules marked as added in phase 3.

Decided 2026-12-04 (Nico): AR Watcher does this; ARCreator stays for clients without a collector.

Choices (2026-12-04, Nico): for programs the proposal allows in steps 4 and 5 (Signed, Starts With), group them by
trusted signer, or by folder when unsigned, and offer every way to allow the group: Signed (when the knowledge
accepts the signature), Starts With on the folders (not for user-writable places) and Hash per file version seen.
A group with only one possible way is not listed. Switching a group turns the chosen way's rules on and the other
ways' rules off; they stay in the list, greyed out, so the admin sees what was set aside. The report lists per group
the way chosen and the alternatives, for the customer.

Built 2026-12-04 (0.3.0): the *Blocked by AR* tab, steps 2-4 below. An event is linked to a program by a data string
equal to the program's path; without a recorded start the path and a SHA-256 are taken from the data by their form.
Not yet: loading the active set from a Console configuration export (step 1 uses a saved rule set), and the check of
the 5004 time against the configuration's date.

**Lab questions (SessionLab, before building).** Both answered 2026-12-04 by the block test in `lab/runbook.html`;
the answers are internal and live in `rules-knowledge.json` (`record` entries).

1. When AR blocks a program, does the Kernel-Process provider still report a process start for it (so the collector
   has hash, signer and ACL), or is the process never created? UNKNOWN. If not, the viewer has to read hash and signer
   from the file afterwards (only when it is still there and readable from the admin machine) or leave the rule to a
   path match.
2. Do the 5002/5003 event data carry anything beyond user and path, such as the rule that decided or the match type?
   UNKNOWN (the collector keeps the event data as is, so one recording on the lab client answers it).

Both can be answered on ManCL695-01: the ARWatcher-test configuration with a small "deny all, except" set on lk-arw1,
one program started that the set does not allow, then the mirrored JSON lines read on the share.
