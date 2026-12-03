# Stratusphere UX — UI Kit

A high-fidelity, click-through recreation of the **Stratusphere UX** web console
(the Angular + PrimeNG "Aura" + Tailwind app in `src/`). These are cosmetic
recreations for mocks and prototypes — not production logic.

## Run it
Open `index.html`. It lands on the **Overview dashboard** (the product's most
representative view). The full **Login** screen is reachable via the avatar
menu (top-right) → **Logout**. Append `#app` to skip login on reload.

## What's covered
- **App shell** — fixed primary-blue header (menu toggle, Liquidware logo,
  version tag, centered search, help, avatar + user menu with dark-mode toggle),
  collapsible 250px **side navigation** (grouped: Dashboards / Environment /
  Administration, mixing PrimeIcons + Material Symbols), and an icon breadcrumb
  row (`home › section › page` with per-crumb glyphs).
- **Login** — frost-glass form panel over the primary-950 + hex-honeycomb
  background; domain select, pill inputs with leading icons, password reveal,
  Remember-me, License-info / Sign-In actions.
- **Overview dashboard** (`Summary` tab) — date-range + Sort / Filters / Refresh
  / Settings controls; the real tab set (Summary / Resources / Application
  Experience / Login Experience / Asset Management); two **Observed** count bars
  (Machines / Users); and the real widget mix — **GFP donut** widgets (center
  %+label, Good/Fair/Poor-UX legend, Min/Avg/Peak footer), **vertical-bar**
  widgets (some with a source dropdown), **Top-N table** widgets with pagers, and
  a **No data available** widget.
- **Individual Views** — browser-style view tabs (machine/user), Filters(1) +
  Clear-filters controls, the 11 metric sub-tabs, and a grid of detail cards
  (Machine, OS, User Experience, CPU/RAM/Disk/Network utilization with blue area
  sparklines, GPU/NPU empty states).
- **Detailed Views** — the **heatmap data table**: letter-graded UX Score column
  (A+/A/A-/B+ colored fills) and severity-shaded metric cells (pale-yellow →
  orange → red, white text on severe) using the exact API colors, sticky
  headers, sort affordances, and a footer pager. Values are real sample rows.
- **Dark mode** — full theme via the user menu; swaps to the near-black navy
  canvas with the hex texture bleeding in and translucent primary-tinted cards.
- Other nav destinations render a labelled stub (shell + GFP language shared).

These screens were calibrated against real product screenshots (v6.7.1) in both
light and dark mode.

## Files
- `index.html` — entry point; wires login ↔ shell and routes the nav.
- `kit.css` — all shell, login, widget, table, heatmap, and dark-mode styles
  (imports the root `colors_and_type.css`).
- `data.jsx` — nav model, tabs, GFP palette, Overview widget set, Individual-view
  cards, and the Detailed-view heatmap columns + sample rows.
- `LoginScreen.jsx` — the login page.
- `Shell.jsx` — `AppHeader`, `SideNav`, `Breadcrumbs`.
- `Widgets.jsx` — `ObservedBar`, `OverviewWidget` (donut / bar / table / no-data),
  `OverviewControls`.
- `Overview.jsx` — the Overview dashboard page + generic `Stub`.
- `IndividualViews.jsx` — per-machine detail dashboard + `Sparkline`.
- `DetailedViews.jsx` — the heatmap data table.

## Notes & substitutions
- **PrimeIcons** load from CDN (`unpkg`); the codebase ships the CSS classes but
  not the `.woff2`. Class names (`pi pi-*`) match the product exactly. **Inter**
  and **Material Symbols Rounded** are self-hosted from `../../fonts/`.
- Built with React 18 + in-browser Babel for portability; the real app is
  Angular. Components are simplified, presentational versions of the originals.
