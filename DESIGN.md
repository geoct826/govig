---
name: Govig
description: Annotated Agent Brief — vellum construction plan for an agentic App Engine SPA framework
colors:
  vellum: "#f4f1ea"
  navy-ink: "#0b1f33"
  plan-cyan: "#2a6f97"
  callout: "#c45c26"
  callout-foreground: "#f7f3ea"
  plan-muted: "#4a6f8a"
typography:
  display:
    fontFamily: "Source Serif 4 Variable, Source Serif 4, serif"
    fontSize: "3rem"
    fontWeight: 600
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Source Serif 4 Variable, Source Serif 4, serif"
    fontSize: "1.875rem"
    fontWeight: 600
    lineHeight: 1.2
    letterSpacing: "-0.01em"
  body:
    fontFamily: "Source Sans 3 Variable, Source Sans 3, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.75
    letterSpacing: "0em"
  label:
    fontFamily: "IBM Plex Mono, ui-monospace, monospace"
    fontSize: "0.625rem"
    fontWeight: 500
    lineHeight: 1.4
    letterSpacing: "0.14em"
  button-sm:
    fontFamily: "Source Sans 3 Variable, Source Sans 3, sans-serif"
    fontSize: "0.8rem"
    fontWeight: 500
    lineHeight: 1.25
    letterSpacing: "0em"
rounded:
  sm: "0.1rem"
  md: "0.2rem"
  lg: "0.2rem"
spacing:
  sm: "0.5rem"
  md: "1rem"
  lg: "1.5rem"
  xl: "2.5rem"
components:
  button-primary:
    backgroundColor: "{colors.callout}"
    textColor: "{colors.callout-foreground}"
    rounded: "{rounded.sm}"
    padding: "0.5rem 0.625rem"
    height: "2rem"
  button-outline:
    backgroundColor: "{colors.vellum}"
    textColor: "{colors.navy-ink}"
    rounded: "{rounded.sm}"
    padding: "0.5rem 0.625rem"
  card:
    backgroundColor: "#f7f4ed"
    textColor: "{colors.navy-ink}"
    rounded: "{rounded.sm}"
    padding: "1rem"
---

# Design System

## Overview

Govig’s Vite UI is an **Annotated Agent Brief**: one construction-plan sheet for shell, features, GraphQL, and Account. Vellum ground, navy ink, cyan construction lines, and a terracotta callout carry Persuade (CMS home), Read (CMS docs), and Operate (Account / admin / Content) without a second identity. Source of truth for tokens is `src/index.css` (oklch); hex values above are portable aliases. Direction seed: `seed:8c6b427ba57acfe7`.

Public Home routes are **CMS pages** (`feature/pages/`), not Home mounts. Seed copy lives in `feature/pages/seed_data.go`; live edits go through `/admin/content`. The shell chrome is shared; Content and Accounts are Operate tools on the same sheet.

## Colors

- **Vellum** (`--background`): sheet ground for every surface.
- **Navy ink** (`--foreground`): primary text and wordmark.
- **Plan cyan** (`--primary`, `--plan`): construction rules, active nav signal, section leads, outline CTAs.
- **Callout terracotta** (`--callout`): primary actions (Get started, Register, submit, CMS hero/cta buttons).
- Dark mode inverts to a blueprint night: navy field, brighter cyan rules, same callout role.
- Never introduce a third accent. Status/error uses destructive red only for failures.

## Typography

- **Display / headings:** Source Serif 4 (`font-heading`) — page titles and CMS hero headlines.
- **Body:** Source Sans 3 — reading measure on CMS markdown (`prose`) and Account docs.
- **Labels / plate codes:** IBM Plex Mono — form field labels, admin chips, code in empty states.
- No kickers or eyebrows above headings. Hierarchy is size and weight only.

## Layout

- Shell: header stays put; middle row is viewport-height with sidebar and main scrolling independently on desktop. The footer sits at the end of main content (not under the sidebar); on a short page it sits at the bottom of the main pane.
- Brand link: “Govig” on public paths; “Admin” on `/admin…` (links to `/admin`).
- Public rail: mounts with `nav !== false` union published CMS pages with `nav` set. `/account` is `nav: false` (routable, off the rail).
- Path resolve: infrastructure → `/admin…` → `/account…` → other mounts → CMS reader for `/` and other single-segment paths.
- **CMS home (`/`):** `SitePageReader` article (`max-w-3xl`). Seeded first viewport is a **hero** (wordmark-scale headline, plan-cyan tagline, callout primary) plus a **list** titled “Project plan” (four plan bullets as text, not dashed zone cards), then markdown and a bordered **cta**. Multiple hero/cta blocks are allowed.
- **CMS docs** (`/get-started`, `/hosting`, …): same reader; title + plan-cyan lead when no hero; markdown / steps / list / cta blocks. Empty Datastore shows the seed-pages empty state.
- **Account** (`/account`): same measure (`max-w-3xl`), plan-cyan lead, sectioned STE copy. Overlays: centered dialog card on dimmed sheet.
- **Admin hub** (`/admin`) and tools: centered panes (`max-w-3xl` hub, wider tables for Accounts / Content). On `/admin…` the public sidebar is empty; Admin section lists allowed tools.
- Mobile: page nav moves into the footer as a multi-column strip (scroll sideways if needed); desktop keeps the resizable sidebar.

## Elevation & Depth

- Prefer tonal layering and 1px plan-colored borders over stacked cards.
- Soft shadows only where the callout CTA already uses them. No hard offset / neobrutalist blocks.
- Active nav draws a short cyan signal tick (`plan-signal` fade-in).
- CMS cta blocks use a light plan border + `bg-card/60` panel, not a marketing card grid.

## Shapes

- Small radii (`--radius: 0.2rem`) — technical sheet, not soft SaaS pills.
- Hero and primary CTAs are squared callout fills (no pill). Outline links use plan border.
- Plan language in content is typographic (list/steps/markdown), not a separate crease-arc frame component.

## Components

- **CMS blocks** (`feature/pages/render.tsx`): `markdown`, `list`, `steps`, `hero`, `cta`. Keep new public Home structure in these kinds; do not revive a hard-coded Home page component.
- **Button:** default = callout fill; outline/secondary = plan border; link = plan underline.
- **Card:** plan border, light sheet fill; used for Account forms and CMS cta panels.
- **Form fields:** mono uppercase labels; plan-bordered inputs.
- **Sidebar / admin chips:** active state gets plan border + cyan tick.
- **Footer:** wordmark “Govig”; on mobile, page nav sits above it.

## Do's and Don'ts

**Do**

- Keep new screens on CSS variables in `src/index.css`.
- Put primary actions in callout terracotta; structure and wayfinding in plan cyan.
- Edit public Home composition via CMS seed or `/admin/content`, not by re-registering Home mounts.
- Use Impeccable (`.cursor/skills/impeccable`) for UI design work; STE100 for public CMS and Account prose.

**Don't**

- Don’t rebuild a centered SaaS hero with three equal icon cards as the home structure.
- Don’t reintroduce a hard-coded `feature/home/page.tsx` plan-frame when the CMS reader already owns `/`.
- Don’t use monospace as decoration outside code, plates, or labels.
- Don’t invent logos, customers, or benchmarks; wordmark “Govig” and the plan language (Shell / Features / Hosting / Account) are the brand.
- Don’t add gradient text, glass chrome, or left accent borders on cards.
