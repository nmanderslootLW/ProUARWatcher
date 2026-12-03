---
name: liquidware-design
description: Use this skill to generate well-branded interfaces and assets for Liquidware (Stratusphere UX), either for production or throwaway prototypes/mocks/etc. Contains essential design guidelines, colors, type, fonts, assets, and UI kit components for prototyping.
user-invocable: true
---

Read the `README.md` file within this skill, and explore the other available files.

This is the design system for **Liquidware's Stratusphere UX** — an enterprise
digital-experience-monitoring console (Angular + PrimeNG "Aura" + Tailwind). Its
defining trait is the **Good / Fair / Poor (GFP)** color language and a dense,
calm, blue-and-zinc operations-tool aesthetic. The signature texture is the
pale-blue **hex honeycomb** bleeding in from the left.

Key files:
- `README.md` — product context, content fundamentals, visual foundations, iconography.
- `colors_and_type.css` — all design tokens (color scales, GFP, radii, shadows, spacing, type) + semantic type classes. Import this to start.
- `assets/` — logos (light/dark wordmark + circular app icon), hex background.
- `fonts/` — Inter (variable, self-hosted), Material Symbols Rounded (self-hosted), PrimeIcons CSS (CDN-backed).
- `preview/` — rendered token/component specimen cards.
- `ui_kits/stratusphere-ux/` — high-fidelity recreation of the web console (app shell, login, GFP dashboard widgets); see its own `README.md`.

If creating visual artifacts (slides, mocks, throwaway prototypes, etc), copy
assets out and create static HTML files for the user to view. If working on
production code, copy assets and read the rules here to become an expert in
designing with this brand.

If the user invokes this skill without any other guidance, ask them what they
want to build or design, ask some questions, and act as an expert designer who
outputs HTML artifacts _or_ production code, depending on the need.

Brand guardrails: Title Case UI labels; never use emoji; one font family (Inter);
use GFP green/yellow/red only as data status; whisper-soft card shadows; sm (4px)
radius on controls, lg (8px) on cards; restrained 150–250ms fades only; the hex
texture is the only decoration — no gradients.
