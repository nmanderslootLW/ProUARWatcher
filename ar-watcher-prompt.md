# Prompt: AR Watcher (new project)

Paste everything below the line into a new Claude Code session opened on an empty folder (for example
`C:\ARWatcher`). It is self-contained. Lab knowledge that has not been through product management is NOT in this
prompt; the prompt says where it plugs in.

---

You are building **AR Watcher**, a small internal Liquidware tool for Windows. Chat with me (Nico) in Dutch; code,
comments, docs and changelog in English.

## What it does

A ProfileUnity admin wants to switch on **Application Restrictions (AR)** in "deny all, except" mode without breaking
what users need. AR Watcher runs for a learning period on one or more Windows clients, records every program that
starts, and at the end recommends a set of AR rules, with the reason for each rule, and writes them as a configuration
the ProfileUnity Management Console can import.

Three parts in one Go program (single exe, `arwatcher.exe`):

1. **Collector** (`arwatcher.exe collect`): runs as a Windows service under LocalSystem during the learning period.
   Records each process start in every session: time (UTC), user (SID and name), session id, full image path, parent
   image path, command line hash (not the command line itself), file SHA-256, Authenticode signer (the certificate's
   subject CN exactly as written, and whether the chain is trusted), file version info, and a path class (below). It
   also reads, when present, the ProfileUnity AR events (Application log, source "Liquidware Application Restriction",
   ids 5002 blocked in allow-list mode, 5003 blocked in deny-list mode, 5004 policy loaded). Writes JSON lines to a
   local file with rotation (size cap). Low overhead: event-driven, no polling of the process list.
   - Source of process starts: ETW provider Microsoft-Windows-Kernel-Process (process start events), consumed from Go
     (for example github.com/bi-zone/etw or a minimal own consumer). Fall back to WMI Win32_ProcessStartTrace only if
     ETW is not available, and say so in the log. Do not require Sysmon or an audit policy change.
2. **Analyser** (`arwatcher.exe recommend <collected files...>`): merges the files of one or more clients, groups the
   starts, and proposes rules (below). Output:
   - `recommendation.json`: every proposed rule with reason, the starts it covers (count, users, first/last seen),
     and the starts no rule covers (to review);
   - `report.html`: a readable single-file report (no CDN, inline CSS) for the admin;
   - `Configuration-ARWatcher-<name>.json`: a full ProfileUnity configuration export containing only the
     ApplicationRestrictions module, ready for the Console's Import (see "Console format").
3. **Viewer** (`arwatcher.exe view`): optional later step; not in the first version.

## Path classes (decide per start)

- `windows`: under %windir% (but see "never allow" below)
- `programfiles`: under %ProgramFiles% or %ProgramFiles(x86)%
- `programdata`, `profile` (anything under the user's profile, including AppData), `temp`
- `userwritable`: any folder the user who started it can write to, decided by an ACL check (AccessCheck against the
  user's token or the user's SID and groups), not by the folder name
- `network`: UNC path; `mapped`: a mapped drive letter (record both the letter path and the resolved UNC)
- `flexapp`: a FlexApp package path (ProfileUnity mounts packages under `C:\F\` on 6.9.5 and later; older clients used
  `C:\FADIA-T\`). Record the full path as seen.
- `other`

## Recommendation rules (first version)

Prefer, in this order, and explain the choice in the reason:
1. **Signed** (match type 5) on the exact certificate subject CN, when the signer is trusted and the program is not in a
   user-writable folder. Group several programs of one signer into one rule.
2. **Starts With** (match type 3) on a folder the users cannot write to, when the programs in it are unsigned or have
   several signers. Never Starts With on `windows` as a whole.
3. **Hash** (match type 2) for an unsigned program that has to run from a user-writable place; warn that a new version
   needs a new hash.
4. Never propose an Allow for a `userwritable`, `profile`, `temp` or `programdata` folder as such. List those starts
   under "review" with the reason.
5. Network paths: propose rules on the UNC path, never on a mapped drive letter. Record both so an admin can see the
   mapping.
6. Add the Deny rules a deny-all lockdown needs for known user-writable folders under %windir%: Starts With
   `C:\Windows\Temp\`, `C:\Windows\Tasks\`, `C:\Windows\System32\Tasks\`, `C:\Windows\SysWOW64\Tasks\` and
   `C:\Windows\System32\Microsoft\Crypto\RSA\MachineKeys\`.
7. Keep the rule order the Console needs: the first rule that applies to a user sets the mode, so the list starts with
   an Allow (deny all, except). Note this in the report.

**Internal rules file.** Some ranking and matching behaviour of AR has been measured in Liquidware's SessionLab but
not yet cleared by product management. Do not guess it. Design the recommender so its preferences and special cases
come from a data file `rules-knowledge.json` (with a version and a label per entry: VERIFIED, DOCS, ASSUMED), shipped
empty except for what is in this prompt. Nico supplies the internal entries later; the report must mark advice that
rests on an internal entry as "Internal - Liquidware only".

## Console format

- AR enums (verified on ProfileUnity 6.9.5): match type `0` Contains, `1` Equals, `2` Hash, `3` Starts With,
  `4` Ends With, `5` Signed; action `0` Allow, `1` Deny.
- The Console rejects a bare `{ "ApplicationRestrictions": [...] }`. Import needs a full configuration export envelope
  (`DateExported`, `ProuVersion`, `Configurations: [ { ...configuration... } ]`, `Filters`, `PortabilityRulesets`,
  `Templates`). Take the exact field names and every other field of an AR item from a real Console export that Nico
  gives you (a configuration with one AR rule of each match type, made in the Console). Never invent a field name; if
  a field is missing from the export, stop and ask.
- The configuration name starts with `ARWatcher-`, and every rule's description starts with `ARW:` plus the reason in
  short, so an admin recognises them.

## Using SessionLab's knowledge (read only)

You may read Nico's SessionLab project at `C:\ProUARLabKit` and use what it knows. **Never change anything there**: no
edits, no new files, no git commands that write, no builds in that folder. Copy code out of it if useful (it is Go, the
same stack).

Where to look:
- `CLAUDE.md`: architecture, the verified AR behaviour section, the lab pitfalls.
- `backend/internal/generator/`: how SessionLab writes Console-importable configurations (envelope, AR items, filters),
  and `backend/internal/generator/example/` for a Contoso template. Reuse its approach for the export writer.
- `backend/internal/console/`: the Console API client (login, import, deploy, FlexApp inventory), if the tool later
  imports directly.
- `client/ar-cases.json`: every AR scenario SessionLab tests, with the rules and the expected outcomes per case;
  plans LKG, LKH, LKI and LKS1-3 are the measured system-drive lockdowns.
- `docs/reference/` and `docs/guides/`: field references and how the lab works.
- `findings/` and `CLAUDE.local.md`: lab results that product management has **not** cleared yet. You may read them to
  fill `rules-knowledge.json`, but that content stays **internal**: only in `rules-knowledge.json` (which is
  gitignored in this project), each entry labelled "Internal - Liquidware only" with the SessionLab source it came
  from, never in code, comments, tests, docs, commit messages or the report's general text. When unsure whether
  something is internal, treat it as internal and ask Nico.

## Constraints

- Lab and test machines only until Nico says otherwise. Never on his own laptop.
- Never log or store passwords, tokens or command lines (only their hash). User names and paths stay on the client and
  in the output files; add a `--redact` option that replaces user names and the profile part of paths before sharing.
- No customer names anywhere: code, tests, fixtures, docs, commit messages, file names. Examples use Contoso and
  Northwind.
- Internal tool: output and docs carry "Internal - Liquidware only". No severity assessment of anything found.
- Sign the exe (Defender flags unsigned tools that watch processes); ask Nico which certificate.
- Go, pinned version in go.mod; no CGO if avoidable; `go vet` and `go test ./...` clean; unit tests for the path
  classes (with a temp folder and ACLs), the recommender (fixtures with Contoso programs) and the export writer
  (golden file).
- Build it to the Liquidware Spark standards if Nico points you at them (licence, SBOM, Grype scan, version shown to
  the user).
- Git: local repository; ask Nico before adding any remote. Never a public repository.

## How to work

1. Read this prompt, then propose a short design (files, packages, data formats, what the first version leaves out)
   and ask me what you need: the Console export, the certificate, the test clients.
2. Build the collector and the analyser with tests; run the collector on one lab client for a day; show the report.
3. Validate the recommendation: import it in a lab Console on a test user and check nothing everyday breaks. If Nico's
   SessionLab is available, the recommendation can be run there as a test plan.
4. Keep a `CHANGELOG.md` and a `README.md` with how to install, run, collect and import.
