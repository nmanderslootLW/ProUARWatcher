# Sparks Tool Project Review Checklist

**Audience:** Sales Engineers submitting a tool, script, integration, or utility for release under the Liquidware Sparks Tool License.
**Purpose:** Self-review before submission. Complete every item, attach the evidence listed, sign the attestation at the bottom, and submit with your project.

> Much of this code is AI-generated. AI tools are confidently wrong about exactly the things on this list — they hardcode `MM/DD/YYYY`, reach for CDNs, assume ASCII, and invent dependency versions. Do not assume the generated code got these right because it runs on your machine.

---

## How to use this document

1. **Audit before you change anything.** Work top to bottom and record findings first — see "Audit first, then confirm" below. No edits until the summary of needed changes has been reviewed and approved.
2. Each item has a **Requirement** (what must be true), **What to check**, and **Evidence** (what you attach or point to).
3. Mark each item **Pass**, **Fail — fixed**, or **N/A with reason**. "N/A" needs a sentence of justification; "it probably doesn't matter" is not a justification.
4. Once changes are approved and applied, re-run the affected checks. Do not submit with known failures unless you have a written exception.
5. Fill in the **Submission Summary** and **Attestation** at the end.

Tooling is your choice, with two exceptions: the SBOM format is fixed (CycloneDX 1.6 JSON, §4) and the vulnerability scanner is fixed (**Grype**, §5). Otherwise this document states what must be true and what evidence must exist, not how you get there.

---

## Audit first, then confirm before changing anything

**This review is read-only until the SE approves the changes.** Whoever or whatever runs it — you working through it by hand, or an AI assistant you hand this file to — must complete the full audit, report findings, and get an explicit go-ahead before editing a single file.

Run it in three phases:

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
