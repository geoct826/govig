# Public documentation (in-app)

Public framework docs live as **CMS pages in the shell**, not on a separate docs host and not under a `/docs` prefix. Agent as-builts stay in `docs/`.

## Ownership

- **Pages CMS** (`feature/pages/`) owns published Home routes (`/`, `/get-started`, …). Seed with `govig seed-pages` (`docs/pages.md`).
- **Account** (`feature/account/`) keeps `/account` as **feature documentation** (`nav: false`). Agent as-builts stay in `docs/account-flow.md` and related task writeups.
- **Home** (`feature/home/`) keeps an empty `pages` export so the domain glob stays stable; it registers no routes.

## Sidebar

Published CMS pages with `nav` set join mounts that keep `nav !== false`. Account stays out of the rail. Copy is feature description, not a how-to encyclopedia. Get started is the main procedural on-ramp.

## Writing

Public Home and Account prose follows `.cursor/skills/asd-ste100` (STE-flavored for explanatory pages, Strict for procedures).

## UI design skill

Vite UI design defaults to the `impeccable` skill (`.cursor/skills/impeccable`). See `PRODUCT.md` and `DESIGN.md`.

## Client navigation

In-app same-origin links use client navigation (`docs/navigation.md`).
