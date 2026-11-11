---
version: 1
slug: "feature-home-page-tsx"
primary_target: "feature/pages/reader.tsx"
related_targets:
  - "feature/pages/seed_data.go"
  - "src/components/shell/product-shell.tsx"
---

# Surface: /

## Mode
Persuade (world-establishing). Shared visual world also covers Read docs and Operate Account/admin.

## Audience and job
Developers evaluating Govig who need to understand capabilities and start building. Secondary admins use the same shell.

## Action
Primary: Get started (/get-started). Secondary: browse Hosting, Concepts, Building via the sidebar and Project plan list.

## Constraints
Keep routes, GraphQL/auth, STE100 factual copy. No invented customers or logos. Code-led build.

## Direction contract

THESIS: Govig is one annotated construction plan — shell, features, GraphQL, and Account labeled on a single sheet — not a generic SaaS hero with equal cards.

OWN-WORLD: Vellum ground (#f4f1ea), navy ink (#0b1f33), cyan construction lines (#2a6f97), terracotta callout (#c45c26). Display: Source Serif. Body: Source Sans. Plate codes and field labels in mono. CMS hero + plan list + cta blocks; signal-lit connectors on active nav.

STORY: Visitor understands one App Engine project holds the SPA shell and domains; believes it is clean and extensible for agentic work; clicks Get started.

FIRST VIEWPORT: Shell wordmark Govig in the header. Main: CMS hero (headline Govig, plan-cyan tagline, terracotta Get started) then Project plan list (Shell, Features, Hosting, Account). Sidebar and header remain sheet chrome; composition comes from `SitePageReader` / seed, not a hard-coded Home page.

FORM: Annotated Agent Brief (architectural construction drawings and agent task briefs); position 5 of grounded list; seed:8c6b427ba57acfe7.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
