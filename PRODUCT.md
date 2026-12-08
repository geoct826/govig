# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: developers evaluating or learning the Govig framework who want to understand its capabilities and how to build with it.

Secondary: admin users who operate Account and Content admin (for example Accounts at `/govig/accounts`, Content at `/govig/content`).

## Product Purpose

Govig is a full-stack web framework for Google App Engine. One project holds a Go GraphQL service, a Vite admin SPA, and an Expo product app. Success means a developer can run and extend the stack, an admin can manage accounts and CMS content in Vite, and the Expo app can render published CMS pages.

## Positioning

Govig is a modern platform for agentic development of full-function SPAs that stay clean and extensible — one App Engine–shaped project with feature domains, GraphQL, and a shared Vite shell, not a pile of disconnected services.

## Operating Context

- Local development via the `govig` CLI and App Engine development server.
- CMS pages stored in the API and edited at `/govig/content`; Expo renders them (seed with `govig seed-pages`).
- Account overlays for register, sign-in, verify, invite, reset, profile, and email change (`/govig/account` stays off the Vite rail).
- Admin hub and sidebar tools gated by session scopes (Accounts, Content). Vite `/` redirects to `/govig`.
- Expo product app for web, iOS, and Android with typed GraphQL, CMS home/slug pages, and passwordless email OTP (Vite admin keeps email + password).
- Stage and prod deploys via `govig deploy stage|prod` (`docs/deploy.md`).
- Agents and humans share the same repo rules (`AGENTS.md`, Cursor skills).

## Capabilities and Constraints

- Feature domains register Vite pages, overlays, headers, and admin pages from `feature/<name>/mount.tsx` without editing the shell entrypoints; CMS routes render in Expo, not as Vite mounts.
- API is GraphQL at `/graphql`; sessions use refresh cookies (Vite) and body refresh tokens (Expo) as documented in `docs/account-flow.md`.
- Account prose and CMS seed copy follow the `asd-ste100` skill.
- Vite stack: React, Tailwind CSS, and in-repo UI primitives (shadcn-style). Same-origin navigation is client-side (`src/lib/navigate.ts`) without a full document reload. Visual craft for the Vite UI defaults to the `impeccable` skill.
- Do not invent customers, benchmarks, pricing, or logos that are not in the repo.

## Brand Commitments

- Product name: Govig.
- Feel: modern and clean.
- No separate logo mark is committed yet; wordmark/text “Govig” is the current brand signal.

## Evidence on Hand

- Seeded CMS copy in `feature/pages/seed_data.go` (edit live via `/govig/content`; render in Expo); Account feature docs under `feature/account/`.
- Agent as-builts under `docs/` (including `docs/pages.md`, `docs/deploy.md`, `docs/storage.md`).
- No customer testimonials, press, or brand raster assets on hand. Future work must not fabricate them.

## Product Principles

1. One project, one shell: docs, product, and admin share chrome and conventions.
2. Extensible by feature folders: new domains register; they do not fork the shell.
3. Clean for humans and agents: factual docs, smallest complete change elsewhere, Impeccable for UI craft.
4. App Engine is the runtime truth: Datastore, Memcache, push queues, and cron shape what the product can promise.
5. Trust boundaries stay strict: auth, scopes, and mail flows are not softened for design.
