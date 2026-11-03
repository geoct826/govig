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

Govig’s Vite UI is an **Annotated Agent Brief**: one construction-plan sheet for shell, features, GraphQL, and Account. Vellum ground, navy ink, cyan construction lines, and a terracotta callout carry Persuade (home), Read (docs), and Operate (Account/admin) without a second identity. Source of truth for tokens is `src/index.css` (oklch); hex values above are portable aliases. Direction seed: `seed:8c6b427ba57acfe7`.

## Colors

- **Vellum** (`--background`): sheet ground for every surface.
- **Navy ink** (`--foreground`): primary text and wordmark.
- **Plan cyan** (`--primary`, `--plan`): construction rules, active nav signal, section labels, lead text.
- **Callout terracotta** (`--callout`): primary actions (Get started, Register, submit).
- Dark mode inverts to a blueprint night: navy field, brighter cyan rules, same callout role.
- Never introduce a third accent. Status/error uses destructive red only for failures.

## Typography

- **Display / headings:** Source Serif 4 — plan title lettering.
- **Body:** Source Sans 3 — reading measure on docs.
- **Labels / plate codes:** IBM Plex Mono — zone plates, form field labels, admin “Admin” chip.
- No kickers or eyebrows above headings. Hierarchy is size and weight only.

## Layout

- Shell: header stays put; middle row is viewport-height with sidebar and main scrolling independently on desktop. The footer sits at the end of main content (not under the sidebar); on a short page it sits at the bottom of the main pane.
- Home first viewport: wordmark + offer; crease-arc plan frame with four dashed zones; cantilevered Get started.
- Docs: `DocPage` max-width ~48rem, centered in main, header rule, prose measure, plan-tinted leads. Account docs and Accounts table use the same centering.
- Account overlays: centered dialog card on dimmed sheet; same card/button language.
- Mobile: page nav moves into the footer as a multi-column strip (scroll sideways if needed); desktop keeps the resizable sidebar.

## Elevation & Depth

- Prefer tonal layering and 1px plan-colored borders over stacked cards.
- Soft shadows only on the callout CTA (`0 2–4px` blur). No hard offset / neobrutalist blocks.
- Active nav draws a short cyan signal tick (`plan-signal` fade-in).

## Shapes

- Small radii (`--radius: 0.2rem`) — technical sheet, not soft SaaS pills.
- Plan frame: squared sheet with a large top-right rounded crease.
- Zones: dashed cyan boxes, not filled marketing cards.

## Components

- **Button:** default = callout fill; outline/secondary = plan border; link = plan underline.
- **Card:** plan border, light sheet fill; used for Account forms.
- **Form fields:** mono uppercase labels; plan-bordered inputs.
- **Sidebar / admin chips:** active state gets plan border + cyan tick.
- **Footer:** wordmark “Govig”; on mobile, page nav sits above it.

## Do's and Don'ts

**Do**

- Keep new screens on CSS variables in `src/index.css`.
- Put primary actions in callout terracotta; structure and wayfinding in plan cyan.
- Use Impeccable (`.cursor/skills/impeccable`) for UI design work; STE100 for public docs prose.

**Don't**

- Don’t rebuild a centered SaaS hero with three equal icon cards as the home structure.
- Don’t use monospace as decoration outside code, plates, or labels.
- Don’t invent logos, customers, or benchmarks; wordmark “Govig” and the plan diagram are the brand.
- Don’t add gradient text, glass chrome, or left accent borders on cards.
