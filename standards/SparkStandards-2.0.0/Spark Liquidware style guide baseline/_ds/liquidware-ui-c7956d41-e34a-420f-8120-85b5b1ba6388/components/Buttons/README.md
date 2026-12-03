# Buttons

Filled primary `p-primary-600` → hover `p-primary-700` → active `p-primary-800`; outlined and text buttons hover to a faint primary wash.

- Labels are imperative verbs in Title Case ("Apply", "Cancel", "Save", "Run", "Modify", "Rename", "Refresh", "Share", "Sign In") at 400 weight, deliberately not bold.
- Radius `radius-sm`, 32px tall; icons are PrimeIcons (`pi pi-refresh`, `pi pi-sort`, `pi pi-filter`).
- Outlined/text hover: `color-mix(primary, transparent ~84–92%)`; active uses the same or a slightly stronger wash.
- No shrink or scale press effects: state is communicated by color, not transform.
- The preview's classes (`.btn`, `.btn-primary`, `.btn-outlined`, `.btn-outlined-primary`, `.btn-text`) are in `components/bundle.css`; the product renders PrimeNG buttons.
