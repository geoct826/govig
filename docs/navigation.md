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

There is no React Router. Mounted pages and overlays come from `feature/*/mount.tsx` and `admin-page.tsx` (`docs/feature.md`). Published CMS nav paths join that page set for overlay memory and the public rail (`docs/pages.md`). Path resolve order is infrastructure → `/admin…` → `/account…` → other mounts → CMS reader.

## What happens on a click

1. Left-click a same-origin `<a>` with no modifier keys, no `target="_blank"`, and no `download`.
2. The click handler calls `navigate`, which remembers the current product/admin page when the target is an overlay (Account dialogs under `/account/…`).
3. `history.pushState` sets the path; listeners re-render; the window and the shell `main` scroll to the top.
4. Public paths fire a GA4 `page_view` when measurement is configured (`docs/analytics.md`).

Ctrl/Cmd/Shift/Alt-click and middle-click keep the browser default (new tab / full load). Cross-origin links still use a full assign.

## What features should do

- Prefer ordinary `<a href="/path">` for in-app links. The shell intercepts them.
- For code-driven moves, call `navigate("/path")` or `navigate("/path", { replace: true })`.
- When a component must track the path, use `usePathname()` — do not read `window.location.pathname` once and assume it stays fixed.
- Do not add a router package for product screens.

## Overlays

Account dialogs stay overlay paths under `/account/…`. Do not call `rememberOverlayPage` before opening one — `navigate("/account/profile")` (and intercepted `<a href="/account/profile">`) already store the page underneath. Closing a dialog calls `navigate(overlayReturnPath())`. Return is hybrid: an admin underlay stays that admin path; a public or `/account` underlay stays that path; nothing stored returns `/`. Helpers: `src/lib/overlay-page.ts` (`isAdminPath`, `isAccountPath`, `isInfrastructurePath`).
