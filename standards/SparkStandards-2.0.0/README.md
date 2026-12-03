# Spark Standards

Standards and review materials for tools released under the Liquidware Sparks Tool License.

## Project review checklist

`SE-Project-Review-Checklist_v5.md` is **the current standard**. Every project submitted for
release under the Sparks Tool License is reviewed against it.

Earlier versions are kept in place deliberately, not for history's sake: a review already
completed against v3 or v4 can still be read against the document it was actually run under.
Do not delete them, and do not renumber sections in any of them — submissions, exception
requests and review notes cite sections by number.

| file | status |
|---|---|
| [`SE-Project-Review-Checklist_v5.md`](SE-Project-Review-Checklist_v5.md) | Current — use this for new reviews |
| [`SE-Project-Review-Checklist_v4.md`](SE-Project-Review-Checklist_v4.md) | Superseded — retained for reviews completed against it |
| [`SE-Project-Review-Checklist_v3.md`](SE-Project-Review-Checklist_v3.md) | Superseded — retained for reviews completed against it |

The checklist covers what the **tool** must be (§§1–7: encoding, regional formats, external
references, SBOM, vulnerabilities, version visibility, packaged license), what the **review**
must be (§§8–12: sequencing, repeatable evidence, test signal, recorded exceptions, AI-assisted
review), and what the **work itself** must do before and after it happens (§§13–14).

## The design system — `spark-ui/`

**The UI standard, as a package you install rather than a document you read.** Every Sparks
tool built on Go + Angular + Wails consumes this one, so that somebody who has used one tool
can use the next without learning it.

It lives here rather than in a repository of its own for the reason the checklist lives here:
it *is* a standard, and a standard that ships separately from the standards drifts from them.

| path | what it is |
|---|---|
| `spark-ui/src/tokens.css` | the token set — brand ramp, surfaces, the type scale, spacing, and the **GFP** (Good/Fair/Poor) status colours, light and dark |
| `spark-ui/src/spark.preset.ts` | the **PrimeNG preset**. This is the load-bearing part: a shared stylesheet is a suggestion, a shared preset draws the buttons |
| `spark-ui/src/fonts.css`, `spark-ui/fonts/` | Inter, vendored. Nothing is fetched from a CDN — the shells run under `default-src 'self'` |
| `spark-ui/assets/` | the logos and the loading spinner |
| `spark-ui/lint/adherence.oxlintrc.json` | the **adherence lint** — what makes "follows the standard" a gate rather than a claim |

All of it is derived from `Spark Liquidware style guide baseline/`, which stays as the
canvas and the reference; `spark-ui/` is that baseline in the form an Angular application
can install.

### Using it in a Sparks project

```jsonc
// package.json — the repository root IS the package, so no subdirectory is needed
"dependencies": {
  "@liquidware/spark-ui": "github:LiquidwareSparks/SparkStandards#v1.0.0"
}
```

```ts
// app.config.ts — the preset, not a copy of its values
import { providePrimeNG } from 'primeng/config';
import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';
import { createSparkPreset } from '@liquidware/spark-ui';

providePrimeNG({ theme: { preset: createSparkPreset(definePreset, Aura) } });
```

```scss
/* styles.scss */
@use '@liquidware/spark-ui/tokens.css';
@use '@liquidware/spark-ui/fonts.css';
```

`definePreset` and `Aura` are passed IN rather than imported here, because a `file:`-linked
or git-installed package cannot resolve its consumer's copy of a peer dependency. Keep it
that way.

### Releasing a new version

There is no build and no publish step. The repository IS the package, so a release is a
version bump and a tag:

```bash
# 1. bump "version" in package.json
# 2. commit
git tag v1.1.0
git push origin main --tags
```

Consumers then move their dependency to the new tag when they are ready:

```jsonc
"@liquidware/spark-ui": "github:LiquidwareSparks/SparkStandards#v1.1.0"
```

**This is the reason the manifest is at the root rather than inside `spark-ui/`.** The
alternative — a manifest in the subdirectory plus a tarball attached to a GitHub release —
needs `npm pack`, a release, an uploaded asset and a changed URL on every change, and leaves
a built artifact that can fall out of step with the source it came from. Both approaches
need a tag; only one of them needs the rest of that list. The cost of this one is that
`npm install` clones the whole repository, licence PDF and style-guide zip included, into
`node_modules`.

Pin to a tag rather than to `main` in anything that ships. `main` is fine while a consumer
is actively developing against a change that has not been tagged yet.

### What it does not carry yet

**The component layer.** `Spark Liquidware style guide baseline/_ds/…/ui_kits/` has a kit
(`.app-frame`, `.hdr`, `.btn-primary`, `.card`, `.tabbar`, `.dv-table`, `.dv-grade`) and
`spark-ui/` does not package it. That is why the tools currently share a *look* and not a
*flow*: App Studio and FlexApp Smart Update each grew their own names for the same furniture.
Closing that gap — the shell, the page scaffold, the tables, the status pills — is the next
piece of work, and it is what makes "the same UI flow" true rather than aspirational.

One known hole in the tokens while that is done: there is **no text colour for a filled GFP
pill**. The kit's own `.dv-grade` leaves it to the caller, so every consumer hard-codes
white. It needs a token.

## Other contents

| path | what it is |
|---|---|
| `Spark_License(8-4-26).pdf` | The Sparks Tool License, dated 2026-08-04 |
| `Spark Liquidware style guide baseline/` | Liquidware design-system baseline — design tokens, fonts, UI kit, and the style guide canvas |
| `Liquidware-Spark 1.ico` | Spark application icon |

## Contributing

This is a living standard, and the rules for changing it are part of the standard itself —
see **How this document evolves** at the end of the current checklist before proposing an edit.
In short: new requirements are appended with the next number and never renumbered, each one
states what must be *true* rather than how to achieve it, each is added because a real project
needed it and says which, and any change means a version bump plus a revision-history line.
