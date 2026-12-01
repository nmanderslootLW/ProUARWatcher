# Changelog

All notable changes to AR Watcher. Internal - Liquidware only. Versions follow semantic versioning; `VERSION` is the
single source of truth.

## [Unreleased]

### Changed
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
