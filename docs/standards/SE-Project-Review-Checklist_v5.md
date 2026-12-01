# Sparks Tool Project Review Checklist

**Version 5 — the standard for all Sparks tool projects.** Every project submitted for release under the Sparks Tool License is reviewed against this document. v3 and v4 remain on disk, unchanged, for reviews already completed against them.

**Audience:** Sales Engineers submitting a tool, script, integration, or utility for release under the Liquidware Sparks Tool License.
**Purpose:** Self-review before submission. Complete every item, attach the evidence listed, sign the attestation at the bottom, and submit with your project.

> Much of this code is AI-generated. AI tools are confidently wrong about exactly the things on this list — they hardcode `MM/DD/YYYY`, reach for CDNs, assume ASCII, and invent dependency versions. Do not assume the generated code got these right because it runs on your machine.

**What changed in v5:** §§1–12 are unchanged from v4, along with their Submission Summary rows and the Attestation. A project already reviewed against v4 does not need re-reviewing against this file.

What is new is **§13** (establish what already exists before building) and **§14** (the project states where it is and how to continue), plus two tightened bullets in §10. §§1–7 say what the **tool** must be; §§8–12 say what the **review** must be; §§13–14 say what the **work itself** must do before and after it happens.

Both new sections come from one project that lost days to their absence — twice re-deriving facts already committed to its own docs, and twice designing around vendor tooling that was installed on the same machine. Neither failure was a coding mistake, and nothing in §§1–12 would have caught either.

**What changed in v4:** §§1–7 are unchanged from v3, along with their Submission Summary rows and the Attestation. Those requirements did not move, and a project already reviewed against v3 does not need re-reviewing against this file.

What was new in v4 is **§§8–12**, covering how the review itself is run: sequencing, repeatable checks, what the project's own tests are allowed to claim, recorded exceptions, and AI-assisted review.

This document is expected to keep growing — see **How this document evolves** at the end.

---

## How to use this document

1. **Audit before you change anything.** Work top to bottom and record findings first — see "Audit first, then confirm" below. No edits until the summary of needed changes has been reviewed and approved.
2. Each item has a **Requirement** (what must be true), **What to check**, and **Evidence** (what you attach or point to).
3. Mark each item **Pass**, **Fail — fixed**, or **N/A with reason**. "N/A" needs a sentence of justification; "it probably doesn't matter" is not a justification.
4. Once changes are approved and applied, re-run the affected checks. Do not submit with known failures unless you have a written exception.
5. Fill in the **Submission Summary** and **Attestation** at the end.
6. **Read §§8–12 before you start, not after.** They govern how the review is run — the order you work in, what you capture as you go, what you build once instead of five times — and most of it saves nothing if you learn it at the end.

Tooling is your choice, with two exceptions: the SBOM format is fixed (CycloneDX 1.6 JSON, §4) and the vulnerability scanner is fixed (**Grype**, §5). Otherwise this document states what must be true and what evidence must exist, not how you get there.

---

## Audit first, then confirm before changing anything

**This review is read-only until the SE approves the changes.** Whoever or whatever runs it — you working through it by hand, or an AI assistant you hand this file to — must complete the full audit, report findings, and get an explicit go-ahead before editing a single file.

Run it in three phases:

§§8–12 apply across all three phases rather than sitting inside one of them: they are how the phases are run, not a stage within them.

**Phase 1 — Audit (no edits).** Work through §§1–7 against the code as it stands. Record what fails and where. Do not fix anything yet, do not reformat, do not "clean up while you're in there." A review that edits as it goes makes it impossible to tell what was broken from what was churn.

**Phase 2 — Summary of changes needed.** Produce a written summary before touching the code, containing:

- One line per finding: which checklist item, which file(s) and location, what is wrong, what the fix is.
- Findings grouped as **Blocking** (must fix to submit: Critical/High CVEs, undisclosed external endpoints, hardcoded secrets, missing license PDF or SBOM, incompatible licenses) and **Should fix** (everything else).
- Files that will be modified, files that will be added, and any dependency upgrades with old → new versions.
- Anything that needs a decision rather than a fix — an escalation, an exception request, an ambiguous requirement.
- A short note on blast radius: which changes are mechanical and which could alter behavior and need re-testing. Dependency upgrades and encoding changes belong in the second group.

**Phase 3 — Confirm, then change.** Present the summary and ask the SE directly: **"OK to make these changes now?"** Then:

- Wait for an explicit answer. Silence, "looks good," or "sure, whatever" on a list with blocking items is not sufficient — get a clear yes.
- The SE may approve all, approve a subset, or defer. Only make what was approved. Do not bundle in unapproved extras.
- Work on a branch or a copy, never directly on a shared main line, so the changes can be reviewed and reverted.
- After changes are applied, re-run the affected checks, re-test the tool, and regenerate the SBOM (§4) and the Grype scan (§5) — remediation invalidates both. Update the Grype database again before that re-scan (§5a).
- Report back what was actually changed versus what was proposed, and note anything that was deferred so it lands in the Submission Summary.

If you are handing this file to an AI assistant, tell it plainly: *audit only, produce the summary of required changes, and stop and ask before editing anything.* AI tools default to fixing on sight, which is exactly how an unreviewed change ends up in a customer's hands.

---

## 1. Character encoding — double-byte and non-Latin input

**Requirement:** The tool correctly handles double-byte and non-Latin characters end to end — input, processing, storage, display, filenames, and output files — without corruption, truncation, mojibake, or crashes.

**What to check:**

- Source files and any text/config/data files are UTF-8. Declare the encoding explicitly wherever the language or runtime allows it; do not rely on the host's default code page.
- All file reads and writes specify an encoding explicitly. Unspecified encoding is the single most common cause of this failure class, because it works on your machine and breaks on the customer's.
- String length, truncation, padding, and substring logic operate on characters (or grapheme clusters), not bytes. Fixed-width column formatting and log field trimming are frequent offenders.
- Console, log, and UI output renders correctly. On Windows this includes the console code page and PowerShell's output encoding.
- Filenames and directory paths containing non-Latin characters are handled, including paths the tool creates itself.
- Data passed across boundaries survives intact: HTTP requests/responses, command-line arguments, environment variables, database fields, CSV/JSON exports, clipboard.
- Comparison, sorting, and case-insensitive matching behave sanely for non-Latin text. Case folding is not universal — do not assume `ToUpper`/`ToLower` round-trips.
- If output feeds Excel or another consumer that sniffs encoding, confirm it opens correctly (a UTF-8 BOM is sometimes required — decide deliberately, don't leave it to chance).

**Test with, at minimum:** Japanese (日本語データ), Simplified Chinese (简体中文), Korean (한국어), Cyrillic (Данные), and an accented Latin string (Ångström café naïve). Include one string in a filename, one in a data field, and one in user-supplied input.

**Evidence:** Screenshot or captured output showing the test strings surviving a full round trip (input → process → output → re-read), plus the test input file itself.

---

## 2. Regional formats — dates, times, numbers

**Requirement:** The tool behaves correctly for users and systems whose date, time, and number formats differ from US conventions. No ambiguous date is ever written or parsed.

**What to check:**

- **No hardcoded US date formats** for parsing input. `MM/DD/YYYY` and `M/D/YY` are ambiguous: `03/04/2026` is March 4 in the US and 4 March in most of the world. Silent misparsing here corrupts data without an error.
- **Data interchange, logs, filenames, and stored values use ISO 8601** (`YYYY-MM-DD`, `YYYY-MM-DDTHH:MM:SSZ`). This is non-negotiable for anything machine-read or persisted.
- **Display to the user** may use the OS/user locale — but only where the value is being *shown*, never where it is being *stored or compared*.
- Parsing uses an explicit format or explicit culture. Culture-invariant parsing for machine data; user locale only for user-entered input, and then validated.
- Time zones and DST: timestamps are unambiguous. Store UTC with offset; convert for display. Watch date arithmetic that assumes 24-hour days and log correlation across time zones.
- Number formats: decimal comma vs. period (`1.234,56` vs. `1,234.56`), digit grouping, and negative/currency formats. Never parse a user- or system-supplied number with an assumed culture.
- Sorting and filtering by date operate on date values, not on formatted strings.
- First day of week, week numbering, and month/day names are not hardcoded to English if surfaced to users.
- Non-Gregorian calendars and non-Arabic digits: at minimum, don't crash.

**Test with:** at least one non-US locale (e.g., `de-DE`, `en-GB`, `ja-JP`) set at the OS or process level, and a UTC±non-zero time zone. Confirm identical, correct results.

**Evidence:** Output from the tool run under a non-US locale and non-US time zone alongside the US baseline, showing equivalent correct results.

---

## 3. External references — URLs, CDNs, and remote code

**Requirement:** The tool contains no unnecessary or undisclosed outbound references. Every remaining external reference is intentional, documented, and justified.

**What to check:**

- **No CDN-loaded runtime dependencies.** AI-generated front-end code routinely pulls JS/CSS frameworks, fonts, and icon sets from public CDNs. Every one of these is a live third-party dependency in the customer's environment, an availability risk, a supply-chain risk, and a data-leak vector. Vendor these assets locally.
- **No remote code execution or fetch-then-run patterns.** Nothing downloads and executes a script, installer, module, or payload at runtime.
- **No telemetry, analytics, error reporting, or "phone home"** behavior of any kind unless explicitly approved and disclosed.
- **No external fonts, images, favicons, tracking pixels, or web-embedded content** loaded at runtime.
- **No AI/LLM or other third-party API endpoints** unless that is a documented, approved function of the tool.
- **No internal Liquidware hosts, staging environments, internal IPs, or non-public endpoints** left in the code.
- **No placeholder, personal, or scratch URLs** — pastebin, personal repos, ngrok/tunnel hosts, `localhost` assumptions baked into shipped defaults, or an AI-hallucinated documentation link.
- **No credentials, API keys, tokens, connection strings, or webhook URLs** in source, config, comments, or commit history. Anything found must be rotated, not just deleted.
- Search comments, docstrings, README, HTML/CSS/JS, config files, templates, and any embedded resources — not just executable code.
- The tool must work in an air-gapped or egress-restricted environment, or clearly state at install and run time which endpoints it needs and why. Many customer environments have no outbound internet.
- Any remaining outbound call must use TLS with certificate validation enabled. No disabled cert checks, no plain HTTP.

**Evidence:** A list of every external reference found and its disposition (removed / vendored locally / retained + justification). If any are retained, list host, purpose, data transmitted, and whether the tool degrades gracefully when the host is unreachable. State this list explicitly as "none" if it is empty.

---

## 4. Open source components and SBOM

**Requirement:** All third-party and open source components are identified, and the project ships a machine-readable SBOM.

**What to check:**

- Identify every third-party component: declared package-manager dependencies, transitive dependencies, vendored/copied source, bundled binaries, container base images, and copy-pasted snippets from Stack Overflow, blogs, GitHub, or AI output.
- **AI-generated code frequently contains copied open source without attribution, and invents package names and versions that do not exist.** Verify every dependency actually exists at the version pinned, and that it is the package you intended (watch for typosquats and name-alike packages).
- Dependency versions are pinned, not floating (`latest`, `*`, or an open range).
- Confirm every component's license is compatible with distribution under the Sparks Tool License. Escalate before submission if you find anything copyleft (GPL/AGPL/LGPL), source-available-but-not-open (SSPL, BUSL, Elastic), non-commercial, or unlicensed. Unlicensed code has no grant at all and cannot ship.
- Third-party license texts and required attribution notices are included with the tool. See §3 of the Sparks Tool License — Third Party Terms apply in addition to or in lieu of the Sparks license.

**SBOM requirement — exact format:**

- **CycloneDX 1.6**, **JSON** encoding, machine-readable, valid against the CycloneDX 1.6 JSON schema.
- Committed in the repository at a predictable path, and **shipped in the distributed artifact next to the Sparks License PDF** where the end user can find and consume it — see §7 for the packaging layout. The SBOM is an end-user deliverable, not just an internal review artifact.
- Every component entry includes:
  - `name` and exact resolved `version`
  - **`purl`** — a valid Package URL (e.g., `pkg:npm/lodash@4.17.21`, `pkg:nuget/Newtonsoft.Json@13.0.3`, `pkg:pypi/requests@2.32.3`)
  - **`licenses`** — using **SPDX license identifiers** (`MIT`, `Apache-2.0`, `BSD-3-Clause`); use an SPDX expression for dual/multi-licensing, and a named license with text for anything without an SPDX ID
  - a hash where available, and `type` (library, application, framework, container, file)
- Includes **transitive** dependencies, not just direct ones.
- `metadata` identifies the tool being described (name, version — matching the version from §6) and the SBOM generation timestamp.
- The SBOM is regenerated whenever dependencies change, and **the version that ships is the final one — generated after all CVE remediation in §5 is complete**. An SBOM listing the pre-upgrade versions is worse than none, because it tells the customer's security team to look for vulnerabilities that are no longer there and hides the components that actually shipped.
- If the project genuinely has **zero** third-party components, still produce a valid CycloneDX 1.6 JSON SBOM with an empty components list and say so explicitly — "no open source" is a claim that needs evidence, not an omission.

**Evidence:** The final `bom.cdx.json` file, confirmation it validates against the CycloneDX 1.6 JSON schema, its path inside the distributed artifact, and a short license summary listing each distinct SPDX ID found.

---

## 5. Vulnerabilities — no Critical or High

**Requirement:** No component in the SBOM has a known **Critical** or **High** severity vulnerability at submission time. **Scanning is done with Grype** — it is the required scanner for this review, so that results are comparable across projects — **and every Grype run must use a current, up-to-date vulnerability database.**

### 5a. Grype database must be current — mandatory

A scan is only as good as the database behind it. An out-of-date database produces a clean report that means nothing, and that clean report is exactly what gets attached as evidence and believed. This is not optional and not a "best effort" item.

- **Update the vulnerability database immediately before every scan.** Not this morning, not last week — before the run whose output you are submitting. If you re-scan after remediation, update again before that run too.
- **Confirm the database is actually current before scanning**, and check the reported build date rather than assuming the update succeeded. An update can silently fail (no network, proxy interception, TLS inspection, rate limiting, expired cache) and leave the previous database in place, and the scan will run happily against it.
- **A stale database is a hard fail for this item.** If the database cannot be updated, the scan does not count — stop and resolve the update problem rather than submitting the result. Do not disable Grype's database age validation, raise its maximum allowed age, or suppress its staleness warning to get a run to complete. If Grype warns or refuses because the database is too old, that is the check working correctly.
- **Treat the database's build date as part of the evidence.** Record the database build/publish date and schema version alongside the scan, and confirm the build date is within a few days of the scan date. Vulnerability data changes daily; a database more than a few days old can miss a newly published Critical entirely.
- **Air-gapped or restricted-network scanning:** if the scanning machine has no outbound access, obtain the current database on a connected machine on the same day and import it, then verify the imported build date before scanning. A locally cached database of unknown age is not acceptable.
- **CI/automated scanning:** the pipeline must fetch a fresh database each run and fail the build if the update fails. Do not cache the database between runs to save time, and do not let a cached-database fallback turn a failed update into a passing scan.
- **The scan feeding your submission must be recent.** Re-run it within a few days of submitting; a passing scan from a month ago says nothing about today's advisories, even if the database was current when it ran.

> Verify the exact flags and config keys against the Grype version you are running. Grype validates database age by default and warns or fails when the database is too old — leave that behavior enabled.

**What else to check:**

- **Scan the CycloneDX SBOM from §4 with Grype**, feeding it the SBOM file rather than re-scanning the source tree, so the scan and the SBOM describe the same set of components. Confirm the SBOM covers the actual resolved dependency tree, not just the manifest — anything missing from the SBOM is invisible to the scan.
- The database is current per §5a. If you skipped that, this whole section is void.
- Capture the scan output in a durable format (JSON or the table output saved to a file), not just a terminal screenshot.
- Do not suppress, ignore-list, or severity-filter findings out of the report to make it pass. If something must be accepted, it goes through the escalation path below and is listed in the submission, not hidden in a config file.
- **Every Critical and High must be resolved by upgrading the affected component** to a fixed version. Upgrade is the default remediation.
- **The SBOM that ships to the customer is the post-remediation one.** Once this section passes, regenerate the SBOM one final time and package that copy (§4, §7). Do not ship the SBOM you scanned at the start of the review.
- Re-run Grype after upgrading, and **regenerate the SBOM** first — the versions in the SBOM must match what actually ships.
- Re-test the tool after dependency upgrades. Upgrades break things; a passing scan on broken code is not a pass.
- If a Critical or High has no fixed version available, escalate before submission with: CVE ID, component, CVSS score, whether the vulnerable code path is reachable from this tool, and any available mitigation. A documented, approved exception is the only way this item passes without an upgrade. "Not exploitable in our use case" is a claim that requires reasoning, not an assertion.
- Medium and Low findings: record them and upgrade where it is low-risk to do so. They do not block submission.
- Also confirm no component is abandoned/deprecated or has been pulled from its registry.

**Evidence:** Grype scan report run against the **final** SBOM, showing zero Critical and zero High, dated within a few days of submission. Must include, alongside the findings: the Grype version, the vulnerability database build/publish date and schema version, and the scan date — with the database build date within a few days of the scan date. A scan report that does not state its database age is not accepted as evidence. Plus the list of components upgraded during remediation and any approved exceptions.

---

## 6. Version number visible to the end user

**Requirement:** The end user can determine exactly which version of the tool they are running, without reading the source.

**What to check:**

- A version is exposed through the tool's normal interface: a `--version` / `-v` flag or `Version` parameter for CLI tools, an About screen or footer for anything with a UI, a startup banner, and the log header.
- The version follows a consistent, ordered scheme (semantic versioning preferred: `MAJOR.MINOR.PATCH`).
- **One source of truth.** The version shown to the user, the version in the SBOM `metadata`, the version in the release artifact/filename, and the version in any embedded file metadata all match. Hardcoding the same string in five places guarantees they will disagree.
- The version is incremented on every release, including fix-only releases.
- A `CHANGELOG.md` records what changed per version.
- Nothing ships as `0.0.0`, `1.0.0-placeholder`, `dev`, or an unreplaced template token.

**Evidence:** Screenshot or captured output of the version being displayed through the user-facing path, plus the matching SBOM `metadata` version.

---

## 7. License PDF and SBOM packaged and visible to the end user

**Requirement:** The tool ships with the current **Liquidware Sparks Tool License and Disclaimer** PDF **and the final SBOM, side by side**, and the end user can actually see both — not just find them if they go looking in the source tree.

**What to check:**

- Both files are included in the repository **and** in every distributed artifact: zip, installer, package, container image, release attachment.
- **They sit together, at or near the top level, in an obvious place.** Something like:

  ```
  <tool-root>/
    Spark_License.pdf          ← Sparks Tool License and Disclaimer, v1.0
    bom.cdx.json               ← CycloneDX 1.6 SBOM, final post-remediation
    THIRD-PARTY-NOTICES.txt    ← third-party license texts (§4)
    README.md
    CHANGELOG.md
    ...
  ```

  A `legal/` or `licenses/` subfolder holding all of them together is fine. Splitting them apart — license at the root, SBOM buried in a build folder — is not.
- The license PDF is the current version (v1.0 dated 8-4-26 at time of writing). Keep the shipped filename free of parentheses and spaces; they break scripts, URLs, and some installers. `Spark_License.pdf` or `Spark_License_v1.0.pdf`.
- The SBOM is the **final** one from §4, generated after CVE remediation, with a version in `metadata` matching the version the user sees per §6.
- **The user is pointed at both.** Meeting the letter of this requirement by burying the files in a subfolder is a fail. At minimum, do all of the following that apply:
  - Reference them in the top-level `README` — near the top, with the license text's own headline warning: *"IMPORTANT: READ BEFORE DOWNLOADING OR USING."* Name the SBOM explicitly and say what it is: a CycloneDX 1.6 inventory of third-party components, provided so the customer's security team can review it against their own policy.
  - Surface both in the tool's About screen / help output / startup banner, alongside the version from §6.
  - For anything with an installer or first-run flow, present or link the license before use.
- Reproduce the license's core disclaimers where the user will see them — that the Tool is a community/field-contributed utility, **not a Liquidware commercial product**, provided **"AS IS" with no warranty, support, or maintenance**, outside Liquidware's standard product development lifecycle, and used at the customer's own risk (License §§1, 5, 6).
- Include the third-party notices and license texts from §4 alongside the Sparks license (License §3).
- Do not remove, alter, or obscure copyright notices or proprietary legends (License §2(e)).
- Do not present or imply the tool is a supported Liquidware product, and do not imply any trademark license (License §7).
- Verify the PDF you are shipping is the current version and that it opens, and that the packaged SBOM is valid JSON matching the final scanned set of components.

**Evidence:** The distributable artifact's file listing showing the license PDF and SBOM together, plus a screenshot of where the end user encounters the references to them (README top, About screen, or first-run screen).

---

## 8. Review sequencing — the expensive steps run once

**Requirement:** The review is run in an order that does not repeat its own expensive steps, and every artifact-level check is run against one build of what will actually ship.

**What to check:**

- §§1–3 complete before remediation begins. They are code-level and do not depend on which dependency versions you end up shipping, so they are not invalidated by §5's upgrades. §§4–7 are coupled, must finish in order, and should therefore run once, against the remediated result.
- Critical and High findings are collected and upgraded in **one round**, not one at a time. Every upgrade invalidates the SBOM (§4), the scan behind it (§5) and the tool test — batching means regenerating, updating the Grype database, re-scanning and re-testing once rather than once per CVE.
- The distributable is built once, and every artifact-level check points at that same build: the packaged SBOM path (§4), the scan input (§5), the user-visible version (§6), and the packaging layout and visibility (§7).
- The version is read from **one source** — a `VERSION` file at the repository root or the equivalent for your stack — by the build, the tool's version output, the SBOM `metadata`, the installer and the artifact filename. §6 requires those to agree; single-sourcing makes that true by construction rather than something re-verified in five places every release.
- Nothing in this section reorders §§4–7 among themselves. Their order is fixed by the coupling described in the Notes.

**Evidence:** The order the sections were run in, the identifier or hash of the single build every artifact-level check ran against, and the path of the one file the version is read from.

---

## 9. Repeatable checks and evidence captured at run time

**Requirement:** Every check that will be run more than once exists as a saved, re-runnable command, and its output is captured to a durable file at the moment it runs.

**What to check:**

- The §3 external-reference sweep is a saved recursive search across **all** file types — comments, docstrings, README, HTML/CSS/JS, config, templates, embedded resources — not a reading exercise. It must be re-runnable unchanged after remediation, because that is when it matters most and when it is most likely to be skipped.
- Each command's output is written to a file named for the checklist item as it runs. §5 already requires this for the Grype report; it applies to every section that produces output.
- Evidence is **not** reconstructed at submission time. A re-run days later is a different run: the Grype database has moved (§5a), and the numbers will not match what was written down.
- Checks that cannot be a command — §1's rendering, §7's About screen and first-run flow — are captured as dated screenshots when the check is performed, not recreated afterwards.
- The saved commands are committed with the project, so the next reviewer runs the same check rather than inventing their own.

**Evidence:** The saved commands (script, build target, or CI step) and the directory of captured outputs, each dated.

---

## 10. Test and gate signal — skips, baselines, and who judges the output

**Requirement:** The project's own tests tell the truth about what is finished, what was verified, and who verified it.

**What to check:**

- Tests that need an absent asset — a large fixture, a signing certificate, a licensed dependency, a machine role — **SKIP with a stated reason rather than fail**. A suite that is red on every machine but one trains everybody to ignore red, which costs more than the check was worth.
- The skip reason names the **actual** condition. "No certificate available" and "not implemented" are different facts; reporting the first when the second is true hides unfinished work behind what looks like an environment problem.
- Any harness with a record or refresh mode for expected results can re-record **exactly one** target. Without a single-target filter, correcting one baseline re-records all of them in the same pass — which promotes every unnoticed regression into the recorded truth and destroys the evidence that anything changed.
- Output that a real consumer will ultimately judge — the OS, an agent, a target application, a customer's importer — is put in front of that consumer at the earliest point it can say anything at all. Round-tripping through your own reader proves your reader and your writer agree; it does not prove either is right, and it passes cleanly on output the real consumer rejects.
- A passing suite is not evidence on its own. Check what the tests actually assert, not that they are green.
- A test that exercises only the **no-op case** proves nothing about the operation. A round-trip asserting "copy it and nothing changed" is a real check of copying and no check at all of the thing that changes something — so the interesting input has its own test. *(v5: a project's two write-path gates both applied an empty change set, so where the operation put its output had never been exercised. It had been putting it in the wrong place, successfully, for weeks.)*
- **Silent success is the failure to design against.** An operation that reports success, leaves a structurally valid artifact, and puts the data somewhere nothing reads is worse than a crash, because nothing surfaces it. Where that shape is possible, the gate asserts the **semantic** outcome — the consumer can see it — not merely that no error was returned.
- A fix for a defect is demonstrated **both ways**: with the fix, the check passes; with the fix disabled, the original failure returns. A fix that was never observed to fail is a change of unknown effect. *(v5: two of one project's three write-path fixes were confirmed this way; the first attempt at explaining a third was wrong, and disabling it is what showed why.)*

**Evidence:** A test run showing skips with their reasons, the single-target record invocation, and — for the consumer check — which consumer was used and what it reported. For a defect fix, the failing and passing runs.

---

## 11. Recorded decisions and exceptions

**Requirement:** Every accepted difference, suppressed warning, or allowed finding carries, in the file that encodes it, what was accepted, why, and who approved it.

**What to check:**

- Allowlists, suppression files, baseline exceptions and config-level ignores each carry a reason and an approver **next to the entry** — not in a commit message, an issue, or a chat thread. Otherwise the next reviewer investigates a settled question from scratch, and so does the one after that.
- The reason states the reasoning, not the conclusion. "Not applicable" is a conclusion; the sentence explaining why it is not applicable is the reason.
- Wildcard and prefix entries get their own justification and extra scrutiny: they accept differences nobody has seen yet.
- Nothing is added to an allowlist to make a run green. §5 forbids this outright for Critical and High CVEs — those need an approved exception recorded in the Submission Summary, never a line in an ignore file.
- The list is short and every entry is still true. An exception that outlived its reason is removed, not inherited.

**Evidence:** The allowlist and suppression files themselves, showing reasons and approvers, plus confirmation that any Critical/High exception also appears in the Submission Summary.

---

## 12. AI-assisted review

**Requirement:** Where an AI assistant runs any part of this review, it audits before it edits, works from a scoped file list, and reports no finding without the command that produced it.

**What to check:**

- The assistant was told plainly, **up front**: audit only, produce the summary of required changes, stop and ask before editing anything. See "Audit first, then confirm." An assistant that edits while auditing produces a diff in which what was broken and what was churn cannot be told apart.
- It was pointed at the files each section actually needs, not at the whole repository.
- **Every reported finding names the command or file that produced it.** "No CDN references found" is a claim about a search; if no search was run, there is no finding. This is the single most useful question to ask an assistant, and the one it is least able to bluff.
- Sessions are kept scoped: finish a section, capture its evidence to a file (§9), start the next one clean. The evidence file is the handoff, so nothing is lost by clearing.
- Parallel helpers are spawned for genuinely independent work — §1 and §3 do not depend on each other — and not for what a single pass would finish. Each helper bills its own work. Mechanical stages, such as collecting file lists or extracting versions, can run on a cheaper model than the review itself.
- What the assistant actually changed is reported against what was proposed and approved (Phase 3), including anything deferred.
- **N/A with reason** if no AI tooling was involved at any point — including code generation, not just review.

**Evidence:** The instruction the assistant was given, the findings list with the command behind each, and the proposed-versus-applied change report from Phase 3.
---

## 13. Establish what already exists before building it

**Requirement:** Before a capability is written, the project has established what the platform, the vendor's own tooling, and its own prior documentation already do — and every claim it is building on is labelled with how well it is known.

**What to check:**

- **The machine is inventoried.** What is installed, and what each thing is an oracle for, is written down: vendor CLIs, SDKs, platform features, certificates, sample data. "Is that tool available?" is answered by reading a file, not by remembering.
- **The vendor's own tool for the job was looked for and driven** before an equivalent was written. If the vendor ships something that already does it, the project either uses it, or records what is wrong with it and why its own version is justified.
- **The project's own docs were read before anything was re-derived.** A measurement already committed does not get taken again. Where a project keeps notes of expensive findings, reading them is part of starting work, not part of finishing it.
- **Every claim carries its confidence:** **VERIFIED** (driven, or read out of the shipping binary, with the evidence named), **ASSUMED** (inferred from an artifact, plausible, unconfirmed), or **UNKNOWN** (not examined). The failure mode is not a missing document — it is an assumption nobody labelled as one, which the next reader takes for a measurement.
- **A format or protocol is matched from a real example, not from a plausible shape.** Where a specification is inferred, the inference is labelled ASSUMED and checked against the real consumer before anything depends on it.
- Out-of-scope areas are named as out of scope, so an investigation that would only inform them is not started.

*(v5: this section exists because one project measured a disk format by hand and invented a container concept for it, while the vendor's own converter and a one-command container builder sat installed on the same machine — and its own docs already said so. Separately it invented a manifest's element names, which three committed real examples would have given it. Neither cost was a bug; both were work that did not need doing.)*

**Evidence:** The environment inventory, and — for each capability built rather than reused — what the vendor tool does, what is wrong with it, or why it does not apply. The confidence labels on the claims the design rests on.

---

## 14. The project states where it is and how to continue

**Requirement:** The repository, not anyone's memory, records what is finished, what is next, and what has already been decided.

**What to check:**

- A **single entry point** in the repository names what to read first, in order, and states the rules a reader could not derive from the code. Where the toolchain auto-loads a file for this, that is the one.
- A **resume section** states, for each piece of work in flight: what is already built, the remaining steps in order, every decision already settled — so it is not re-argued — and the check that proves the work done.
- It is updated **before stopping**, not after: at a handover, a pause, a context reset, or any point work is left part-done. Updating it is part of the work, in the same way updating a doc alongside code is (§9, §11).
- **Nothing load-bearing lives only in a conversation, a chat log, or a task tracker's scratch item.** Those are not durable and are not shared. If losing them would cost re-derivation, it belongs in a committed file.
- Where a decision was settled, the entry records **what was decided and what settled it** — not just the outcome — so a later reader can tell a measurement from a preference.

*(v5: this section exists because a project's context was reset repeatedly and each restart re-derived documented facts at full cost. The fix was cheap — one auto-loaded entry point and one resume section — and it was only written after the same waste happened several times.)*

**Evidence:** The entry-point file and the resume section, with the commit that last updated them; a reviewer should be able to pick the project up from those two alone.

---

## Submission Summary

Fill this in and submit it with the project.

| # | Item | Status | Notes / evidence location |
|---|------|--------|---------------------------|
| 1 | Double-byte / Unicode handling | Pass / Fail-fixed / N/A | |
| 2 | Regional date, time, number formats | Pass / Fail-fixed / N/A | |
| 3 | External URL / CDN references | Pass / Fail-fixed / N/A | |
| 4 | Open source identified + CycloneDX 1.6 JSON SBOM | Pass / Fail-fixed / N/A | |
| 5 | Zero Critical / High CVEs (Grype scan of SBOM, current DB) | Pass / Fail-fixed / N/A | |
| 6 | Version number visible to end user | Pass / Fail-fixed / N/A | |
| 7 | License PDF + SBOM packaged together and visible | Pass / Fail-fixed / N/A | |
| 8 | Review sequencing — one build, one remediation round | Pass / Fail-fixed / N/A | |
| 9 | Repeatable checks, evidence captured at run time | Pass / Fail-fixed / N/A | |
| 10 | Test and gate signal — skips, baselines, real consumer | Pass / Fail-fixed / N/A | |
| 11 | Recorded decisions and exceptions | Pass / Fail-fixed / N/A | |
| 12 | AI-assisted review | Pass / Fail-fixed / N/A | |
| 13 | Prior art established before building; claims labelled | Pass / Fail-fixed / N/A | |
| 14 | Entry point and resume state committed | Pass / Fail-fixed / N/A | |

**Project:** &nbsp;
**Version submitted:** &nbsp;
**Repository / artifact location:** &nbsp;
**Third-party components:** &nbsp; _(count, or "none")_
**Critical / High CVEs outstanding:** &nbsp; _(should be 0; list approved exceptions)_
**Grype version:** &nbsp;
**Grype scan date:** &nbsp;
**Grype DB build date / schema version:** &nbsp; _(must be within a few days of the scan date)_
**External endpoints retained:** &nbsp; _(list, or "none")_
**Open escalations / requested exceptions:** &nbsp;
**Changes approved by (name / date):** &nbsp; _(who signed off on the Phase 2 summary before edits were made)_
**Approved changes deferred, not made:** &nbsp;
**Packaged path of license PDF + SBOM:** &nbsp;
**Checklist version reviewed against:** &nbsp; _(e.g. v4)_
**Changes proposed back to this standard:** &nbsp; _(optional — anything this project learned that belongs in a future version, with the incident or measurement behind it; see "How this document evolves")_

### Attestation

> I have personally verified each item above against the code being submitted, not against what the code was intended to do. Where AI tools generated code in this project, I have reviewed that code for the failure modes described in this checklist. I reviewed and approved the summary of changes before those changes were made, and the changes applied match what was approved. The evidence referenced above exists and is current as of the date below.

**Name:** &nbsp;
**Date (YYYY-MM-DD):** &nbsp;

---

## Notes

- **Run the checks against the artifact you will actually distribute**, not just against your working tree. Build output, bundling, and packaging all change what ships.
- **Items 4, 5, 6, and 7 are coupled and must finish in that order.** Upgrading a dependency to clear a CVE (§5) changes the component set, which means regenerating the SBOM (§4), which changes the version (§6), and only then is the SBOM ready to package next to the license (§7). Running them out of order ships an SBOM that doesn't describe the artifact.
- **Nothing gets changed without the SE saying yes.** Audit, summarize, confirm, then fix — see "Audit first" above. If you find yourself editing code before that summary has been approved, stop.
- **When something fails, fix the code — don't reword the check.** The point of this list is to catch the things AI-generated code gets wrong before a customer does.
- If a requirement genuinely doesn't apply to your project, say so in one sentence in the Notes column. Silence reads as an unfinished review.
- Questions or exception requests go to your reviewer *before* submission, not in the submission.
- **§§8–12 govern how the review is run; §§1–7 govern what the tool is.** If one of the later sections ever seems to conflict with a requirement in §§1–7, the §§1–7 requirement wins — say so, and the later section gets corrected in the next version.
- **§§8–12 are never a reason to skip a check.** Running the review efficiently means not doing the same work twice; it never means doing less of it.

---

## How this document evolves

This is a living standard. It grows when a project finds something the list did not catch, and it is expected to keep doing so.

**Adding a section:**

- New requirements are **appended with the next number** and follow the same shape as everything above: **Requirement** (what must be true), **What to check** (bullets), **Evidence** (what is attached or pointed at). A section without all three is not finished.
- Add a matching row to the Submission Summary. A requirement nobody marks Pass/Fail is a suggestion, not a standard.
- **Do not renumber existing sections.** Submissions, exception requests and review notes cite them by number, and a renumber silently invalidates every one of those references. Sections are added at the end even when a different position would read better.
- State what must be **true**, not how to achieve it. Tooling stays the SE's choice — the two exceptions are the SBOM format (CycloneDX 1.6 JSON, §4) and the scanner (Grype, §5), and adding a third needs the same approval as any other change here.
- **A requirement is added because a real project needed it, and the entry says which.** Where a specific incident or measurement justifies a bullet, keep it in the text — a requirement whose reason is visible survives its author. A requirement nobody has needed yet is not ready to be in a standards document.

**Changing or removing a requirement:**

- Weakening or removing a requirement takes the same approval path as an exception request (§11) and is recorded in the revision history below with its reason.
- Fixing wording, tightening a check, or adding evidence to an existing section does not need a new section — it needs a version bump and a revision-history line.

**Versioning:**

- Increment the version number for any change, note it in the revision history, and **leave the previous file on disk unchanged** — as v3 sits next to v4 — so a review already completed against an earlier version can still be read against the document it was run under.
- Each submission records which version it was reviewed against (Submission Summary).

## Revision history

| version | date | what changed |
|---|---|---|
| v3 | 2026-08-05 | §§1–7, the three-phase "audit first, then confirm" process, and §5a's mandatory Grype database currency rules. |
| v5 | 2026-08-10 | §§1–12, their Submission Summary rows and the Attestation carried forward unchanged. Added §13 (establish what already exists before building it — environment inventory, the vendor's own tool driven first, prior docs read before re-deriving, and every claim labelled VERIFIED / ASSUMED / UNKNOWN) and §14 (the project states where it is and how to continue — one auto-loaded entry point, a resume section updated before stopping, nothing load-bearing living only in a conversation). Tightened §10 with three bullets: a no-op-only test proves nothing about the operation, silent success is the failure to design against, and a defect fix is demonstrated both ways. All from App Studio 2.0 — two re-derivations of its own committed measurements, two capabilities designed around vendor tooling installed on the same machine, and a write path that had been placing payload files where nothing read them because both of its gates applied an empty change set. |
| v4 | 2026-08-09 | §§1–7, the Submission Summary rows for them, and the Attestation carried forward unchanged. Added §8 (review sequencing — one build, one remediation round, single-sourced version), §9 (repeatable checks and evidence captured at run time), §10 (test and gate signal — accurate skips, single-target baseline re-recording, judging output with the real consumer), §11 (recorded decisions and exceptions), §12 (AI-assisted review). Added this section, the revision history, and the Submission Summary fields for the checklist version and for changes proposed back. §§8–12 are drawn from App Studio 2.0 — the parity harness's `-id` filter, an entry reporting a missing certificate for work that had not been written, and the nine defects Windows returned on a volume the project's own reader had accepted. |
