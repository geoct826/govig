# Client navigation

Govig’s Vite shell is a path-driven SPA. Same-origin navigation updates the URL and re-renders the shell **without** a full document reload.

## API

All of this lives in `src/lib/navigate.ts`.

| Export | Use |
|--------|-----|
| `navigate(to, { replace? })` | Programmatic moves (after sign-in, close overlay, redirect). Prefer this over `window.location.assign`. Opening an overlay from a product/admin page remembers that page for return — same as a link click. |
| `usePathname()` | React hook: current `pathname`; re-renders on client nav and back/forward. |
| `getPathname()` / `subscribePath` | Non-React readers. |
| `installClientNavigation(overlayPaths, pagePaths)` | Called once from the product shell. Stores the path sets `navigate` uses for overlay memory, intercepts same-origin `<a>` clicks, and listens for `popstate`. |

There is no React Router. Mounted pages and overlays come from `feature/*/mount.tsx` and `admin-page.tsx` (`docs/feature.md`). CMS pages are not Vite routes; Expo renders them (`docs/pages.md`). Unknown paths inside `/govig/…` show the shell’s missing-page message. Other unmatched paths, including `/`, redirect to `/govig`.

## What happens on a click

1. Left-click a same-origin `<a>` with no modifier keys, no `target="_blank"`, and no `download`.
2. The click handler calls `navigate`, which remembers the current product/admin page when the target is an overlay (Account dialogs under `/govig/account/…`).
3. `history.pushState` sets the path; listeners re-render; the window and the shell `main` scroll to the top.

Ctrl/Cmd/Shift/Alt-click and middle-click keep the browser default (new tab / full load). Cross-origin links still use a full assign.

## What features should do

- Prefer ordinary `<a href="/path">` for in-app links. The shell intercepts them.
- For code-driven moves, call `navigate("/path")` or `navigate("/path", { replace: true })`.
- When a component must track the path, use `usePathname()` — do not read `window.location.pathname` once and assume it stays fixed.
- Use Expo Router for customer screens and these helpers for Vite screens. See [Expo product app](product-app.md).

## Overlays

Account dialogs open under `/govig/account/`. `navigate("/govig/account/profile")` remembers the current page, as does a click on a link to that path. A direct link displays the dialog over `/govig/account`. Dismissing the dialog returns to the remembered page or `/govig`.

Opening a protected admin tool while signed out opens `/govig/account/login`. Successful sign-in returns to the requested admin page. Direct sign-in and sign-in from a public page open `/govig`.

The browser replaces old `/admin` and `/account` paths with their `/govig` equivalents. `/account/sign-in` and `/account/login` both open `/govig/account/login`. The replacement keeps the query and fragment so previously mailed links continue to work.
