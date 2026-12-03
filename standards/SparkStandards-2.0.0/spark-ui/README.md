# @liquidware/spark-ui

The Liquidware **Spark** design system, as something a project can install rather than copy.

---

## Why this exists

The design system already existed, as a folder: `!SparkStandards\Spark Liquidware style guide
baseline\`. That folder is documentation — excellent documentation — and copying from it is
what every Spark tool has done.

Copying does not scale, and there is direct evidence of that in the two tools built so far.
**FlexApp Smart Update and App Studio 2 independently derived the same tokens** — brand 500
base / 600 action / 700 hover / 800 active, Tailwind zinc surfaces, `sm` fields and `lg`
cards, a 14px root, 32px controls. Two teams, the same reading, the same numbers, twice the
work. Nothing was wrong; nothing was shared either.

Where they *did* diverge was the part copying cannot keep in step:

| | FlexApp Smart Update | App Studio 2 (before this package) |
|---|---|---|
| token names | `--p-primary-600` (PrimeNG's) | `--lw-primary` (private) |
| GFP colours | `--fsu-good` | `--lw-verdict-green` |
| icons | PrimeIcons font | hand-drawn inline SVG |
| dark verdicts | lightened | **never overridden — a bug nobody could see** |

Same values, different names. That is the drift mechanism, and it has a specific cost: the
baseline ships `lint/adherence.oxlintrc.json`, which checks for **the standard's token
names**. A project that renames them into a private dialect gets the same pixels and loses
the ability to be checked at all.

---

## What is in here

| path | what it is |
|---|---|
| `src/spark.preset.ts` | The PrimeNG (Aura) preset. **The centre of the system** — see below. |
| `src/tokens.css` | The tokens PrimeNG does not emit: GFP and its heatmap/letter-grade extensions, the type ramp, chrome metrics, frost, shadows, motion. |
| `src/fonts.css` | `@font-face` for Inter var (roman and italic) and Material Symbols Rounded, plus the `.material-icons` class. |
| `fonts/` | The woff2 files. Vendored, never a CDN. PrimeIcons is the exception — it arrives as a peer dependency. |
| `assets/` | The logo lockups, the app-icon mark, the hex texture, the spinner. |
| `lint/adherence.oxlintrc.json` | The machine-checkable adherence rules: no raw hex, no raw px, no non-system fonts. |

### The preset is the centre, and that is the whole design

PrimeNG emits every token in the preset as a CSS custom property — `--p-primary-600`,
`--p-surface-800`, `--p-text-color`, the radii, the focus ring. That is what makes a shared
preset different in kind from a shared stylesheet:

> An application does not have to remember to *use* the tokens, because the components it
> renders are already made of them.

A shared stylesheet is a suggestion. A shared preset is the thing that draws the buttons.

---

## Installing

While this package is unhosted, consume it by path:

```jsonc
// package.json
"dependencies": {
  "@liquidware/spark-ui": "file:../../spark-ui",
  "@primeuix/themes": "3.0.0",
  "primeng": "22.0.0",
  "primeicons": "8.0.0"
}
```

**Third-party versions are pinned, and new ones wait.** The peer dependencies are exact
versions, not ranges, so an install never floats onto a release nobody has looked at. Pin
them exactly in your own `package.json` too, commit the lockfile, and use `npm ci` in CI.

Do not apply an update to a third-party library from a public source (npm, GitHub, PyPI, Go
modules, GitHub Actions, a CDN URL) on a Friday, Saturday or Sunday when that version was
itself published that same Friday, Saturday or Sunday. Supply-chain attackers favour those
days because responders are slowest, and most malicious versions are pulled within hours to
a few days; waiting the window out removes most of the risk. Check the publish date with
`npm view <package> time` before bumping. The one exception is a weekend release that fixes
an actively exploited vulnerability affecting us, and only after it is verified — maintainer
confirmation, an advisory, and a review of the diff.

Bumping a pin here is a release of this package: change the version in `package.json` and
in the block above, then tag (see the root README).

**Where it lives.** The internal mirror is `//pro2026/ProfileUnity/Projects/spark-ui.git`
(`main`, tagged `v1.0.0`), the same convention the other Spark projects follow. The GitHub
repository — `https://github.com/LiquidwareSparks/SparkUI.git` — is the one to depend ON, and
is not created yet.

> **Do not point a dependency at the pro2026 mirror.** App Studio's `checks/standards.ps1`
> flags `pro2026` and UNC paths anywhere in the source tree, and that gate reads
> `package.json`. `github.com/` is allowlisted. The mirror is the backup; GitHub is the URL.

Once the GitHub repository exists, that one line becomes a git URL and nothing else changes:

```jsonc
"@liquidware/spark-ui": "github:LiquidwareSparks/SparkUI#v1.0.0"
```

npm resolves git dependencies natively, so **no private registry is required** to get
versioned, pinned consumption. Tag a release, bump the ref, `npm install`.

> **CI note.** A `file:` dependency needs the sibling checkout present when `npm ci` runs.
> Until the git URL is in place, either check both repositories out side by side or vendor
> this package. Do not let CI fall back to a copy silently — a copy is what this replaces.

## Wiring it up

```ts
// app.config.ts
import { providePrimeNG } from 'primeng/config';
import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';
import { createSparkPreset } from '@liquidware/spark-ui';

// The package ships the DEFINITION and takes your PrimeNG, rather than exporting a
// finished preset — see `createSparkPreset` for why (a linked package resolves its own
// imports from where it really lives, and a second Aura runtime in the bundle is worse).
const SparkPreset = createSparkPreset(definePreset, Aura);

providePrimeNG({
  license: PRIMEUI_LICENSE,
  theme: {
    preset: SparkPreset,
    options: {
      // Whatever the app already toggles — tokens.css answers to all three:
      // `.dark` (what the baseline style guide itself sets), `.spark-dark`,
      // and a `data-theme="dark"` attribute. Use the SAME selector here that
      // the app toggles, so the `--p-*` family and tokens.css flip together.
      darkModeSelector: '[data-theme="dark"]',
      cssLayer: { name: 'primeng', order: 'theme, base, primeng' },
    },
  },
  ripple: false, // Spark motion is fades only
});
```

```scss
// styles.scss — order matters: PrimeNG's theme layer, then these.
@use '@liquidware/spark-ui/fonts.css';
@use '@liquidware/spark-ui/tokens.css';

html { font-size: 14px; } /* 1rem = 14px. Spark is dense by default. */
```

### The licence key

PrimeNG and PrimeIcons 8 are under the **PrimeUI commercial licence**, which requires a key.
Follow the convention FlexApp Smart Update already established:

- `src/environments/primeui-license.ts` — holds the key, and is **gitignored**.
- `src/environments/primeui-license.example.ts` — committed, documents the setup.

The key is a per-organisation credential. It does not belong in version control, and it does
not belong in this package either.

> PrimeIcons **7.0.0 is MIT** and carries the same codepoints. A project that wants the icon
> font without the commercial dependency can pin 7 — that is what App Studio 2 did before
> adopting PrimeNG.

---

## Enforcing it

```bash
npx oxlint --config node_modules/@liquidware/spark-ui/lint/adherence.oxlintrc.json src
```

It flags raw hex colours, raw pixel values and fonts outside the system, and it names the
token you should have used. Wire it into CI beside the other gates; a standard nothing checks
is a document, not a standard.

---

## Changing the system

The baseline folder stays the source of truth for *design*; this package is its
*implementation*. When they disagree, the baseline is right and this is a bug.

Within the baseline folder, `Liquidware Style Guide.dc.html` outranks
`_ds/…/colors_and_type.css` — the CSS is extracted from the shipping Stratusphere console,
and the guide is where Spark states how it differs from it. There are two such differences
and they are listed in the guide's own Overview:

1. Application names read **`Spark - <app name>`**.
2. The top banner / Win32 title bar is **black: `--spark-header-bg` (`#000000`), in light
   mode as well as dark**, with white text and icons (`--p-surface-0`), the light logo
   (`assets/logo-primary-light.svg`), and a **1px `--frame-border-color` bottom border** so
   the bar stays distinct from the near-black canvas in the dark theme.

The second is now in the design system itself (2026-10-14, the baseline README's
"Spark application headers are black", and `tokens.json`'s `spark-header-bg`): black
separates Spark applications from official ones, which keep the brand-blue `header-bg`.
It replaces the earlier `--p-surface-950` (`#09090b`) header. In this package, which is
for Spark applications only, `--header-bg` resolves to `--spark-header-bg`, so an app
styled with `--header-bg` gets the black bar without a change; the bottom border is the
app's to add. Anyone reconciling with `colors_and_type.css` and `kit.css`, which show the
official `--p-primary-600` header, should expect that one to differ.

Two rules that keep it usable:

1. **Never restate a `--p-*` token in `tokens.css`.** It comes from the preset. Two
   definitions is how a system starts disagreeing with itself.
2. **Version every change.** Consumers pin a ref; a moving target is a copy with extra steps.
