# Public documentation (in-app)

Public framework docs live as **product pages in the shell**, not on a separate docs host and not under a `/docs` prefix.

## Ownership

- **Home** (`feature/home/`) registers documentation routes via `pages` in `mount.tsx`.
- **Account** (`feature/account/`) keeps `/account` as **feature documentation** for people who use Account. Agent as-builts stay in `docs/account-flow.md` and related task writeups.

## Sidebar

Home registers a short flat list: Govig (`/`), Get started, Hosting, Concepts, Building, Reference, Operate. Account stays outside Home at `/account`. Copy is feature description, not a how-to encyclopedia. Get started is the main procedural on-ramp. Nested Hosting / Concepts / Building / Reference / Operate child routes were folded into those section pages.

Optional `section` on a page still draws a non-link group label when a domain needs groups. Inside a section, a page nests under another page when its path extends that parent path.

## Writing

Public Home and Account prose follows `.cursor/skills/asd-ste100` (STE-flavored for explanatory pages, Strict for procedures).

## UI design skill

Vite UI design defaults to the `impeccable` skill (`.cursor/skills/impeccable`). See `/building`, `PRODUCT.md`, and `DESIGN.md`.

## Mounting

Multi-page domains export `pages` from `mount.tsx`. See `docs/feature.md`.

## Client navigation

In-app same-origin links use client navigation (`docs/navigation.md`, public guide `/building`).
