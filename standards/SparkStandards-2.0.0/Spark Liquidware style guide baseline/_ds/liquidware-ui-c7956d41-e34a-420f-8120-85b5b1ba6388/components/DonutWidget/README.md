# DonutWidget

The GFP donut widget is the signature data viz: a flat card with a Good/Fair/Poor doughnut and a legend whose counts are colored to match.

- Segments in `good-chart-color`, `fair-chart-color`, `poor-chart-color`; legend counts in `good-color`, `fair-color`, `poor-color` (the lighter `-400` steps in the dark theme).
- Always label the segments "Good", "Fair", "Poor".
- Card: `p-surface-0` with `widget-shadow` and `radius-lg` (dark theme: `p-card-background` with `box-shadow`); the canonical widget is `card-width` × `card-height` (350 × 245px).
- Title at 14px / 500 with a leading PrimeIcon in the primary blue.
- The full widget (center % + label, Min/Avg/Peak footer) is `OverviewWidget` in `ui_kits/stratusphere-ux/Widgets.jsx`.
