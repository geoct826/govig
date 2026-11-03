# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: developers evaluating or learning the Govig framework who want to understand its capabilities and how to build with it.

Secondary: admin users who operate the Account admin surface (for example Accounts at `/persons`).

## Product Purpose

Govig is a full-stack web framework for Google App Engine. One project holds a Go GraphQL service and a Vite React SPA. Success means a developer can learn the stack from in-app docs, run and extend a clean SPA, and an admin can manage accounts in the same product shell.

## Positioning

Govig is a modern platform for agentic development of full-function SPAs that stay clean and extensible — one App Engine–shaped project with feature domains, GraphQL, and a shared Vite shell, not a pile of disconnected services.

## Operating Context

- Local development via the `govig` CLI and App Engine development server.
- In-app public documentation under Home routes (no separate docs host).
- Account overlays for register, sign-in, verify, invite, reset, profile, and email change.
- Admin sidebar pages gated by session scopes.
- Agents and humans share the same repo rules (`AGENTS.md`, Cursor skills).

## Capabilities and Constraints

- Feature domains register pages, overlays, headers, and admin pages from `feature/<name>/mount.tsx` without editing the shell entrypoints.
- API is GraphQL at `/graphql`; sessions use refresh cookies and access tokens as documented in `docs/account-flow.md`.
- Public Home and Account prose follows the `asd-ste100` skill.
- Vite stack: React, Tailwind CSS, and in-repo UI primitives (shadcn-style). Same-origin navigation is client-side (`src/lib/navigate.ts`) without a full document reload. Visual craft for the Vite UI defaults to the `impeccable` skill.
- Do not invent customers, benchmarks, pricing, or logos that are not in the repo.

## Brand Commitments

- Product name: Govig.
- Feel: modern and clean.
- No separate logo mark is committed yet; wordmark/text “Govig” is the current brand signal.

## Evidence on Hand

- In-app documentation copy under `feature/home/` and Account feature docs under `feature/account/`.
- Agent as-builts under `docs/`.
- No customer testimonials, press, or brand raster assets on hand. Future work must not fabricate them.

## Product Principles

1. One project, one shell: docs, product, and admin share chrome and conventions.
2. Extensible by feature folders: new domains register; they do not fork the shell.
3. Clean for humans and agents: factual docs, smallest complete change elsewhere, Impeccable for UI craft.
4. App Engine is the runtime truth: Datastore, Memcache, push queues, and cron shape what the product can promise.
5. Trust boundaries stay strict: auth, scopes, and mail flows are not softened for design.
