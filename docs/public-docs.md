# Public / marketing copy

There is no public docs host in Vite. Customer-facing CMS pages render in the **Expo product app** (`docs/pages.md`). Agent as-builts stay in `docs/`.

Edit live content in Vite at `/govig/content`. The seed in `feature/pages/seed_data.go` supplies defaults for new installations. A later `govig seed-pages` keeps existing slugs. `govig seed-pages --overwrite` replaces those starter pages. See [Pages CMS](pages.md#seed).

## What is live

- **Expo** account screens are under `/account/…` when `EXPO_ACCOUNT=on` (`docs/account-flow.md`). `EXPO_ACCOUNT=off` hides them. Marketing and docs home is `sitePage(slug: "home")` via `apps/mobile/src/ui/cms-blocks.tsx`. Other seeded slugs open at `/[slug]`.
- **Vite** Account overview stays at `/govig/account` (`nav: false`) with operator dialogs. That is admin chrome, not a public docs site.
- **Home** (`feature/home/`) registers no Vite routes.

## Writing

When Account copy on Vite or CMS copy on Expo is explanatory, follow `.cursor/skills/asd-ste100`. Procedures use Strict. Explanatory pages use STE-flavored. Do not add a public CMS renderer in the Vite shell.

## UI design

Vite UI design uses the `impeccable` skill. Expo UI uses Tamagui. See `PRODUCT.md` and `DESIGN.md`.

## Client navigation

Vite same-origin links use client navigation (`docs/navigation.md`). Expo uses Expo Router. Vite `/` redirects to `/govig`.
