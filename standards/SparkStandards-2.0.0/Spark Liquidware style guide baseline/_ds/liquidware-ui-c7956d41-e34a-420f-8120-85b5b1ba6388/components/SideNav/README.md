# SideNav

Side-nav items are grouped under bold primary section labels; hover is `p-surface-200` and the active route takes the `highlight` tint.

- Groups, from the app's own navigation: Dashboards, Environment, Administration.
- Icons mix PrimeIcons (`pi pi-chart-line`) and Material Symbols Rounded ligatures (`devices`, `table_view`), ~16–19px.
- Pinned width `nav-width` (250px); unpinned it is an icon rail. Width transitions at `0.25s ease-in-out`.
- Dark theme, as the UI kit renders it: section labels `p-primary-300`, items `p-surface-100`, hover `p-surface-800`, active icons `p-primary-200`.
- The full navigation is `SideNav` in `ui_kits/stratusphere-ux/Shell.jsx`.
