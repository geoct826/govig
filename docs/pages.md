# Pages CMS

Public Home routes are CMS pages (kind `SitePage` / `SiteBlock`). Agent truth stays in `docs/`. Empty by default: a fresh Datastore has no published Home pitch until `govig seed-pages`.

## Public

`sitePage(slug)` is `RootPublic`. Missing or unpublished returns null. `/` maps to slug `home`. Other paths use a single segment (`/get-started` → `get-started`). Nested paths are not claimed yet. Slug create rejects roots in `reservedSitePageRoots` (`admin`, `account`, `graphql`, `tasks`, `assets`, and `root-…` forms) so CMS cannot collide with shell mounts or backend/static routes.

Cloud `govig seed-pages --project` validates each page and block with `model.PrepareSitePage` / `PrepareSiteBlock` before Datastore Put (same rules as local seed).

`sitePagesNav` lists published pages with `nav` set. The shell merges that list with mounts that keep `nav !== false`. `/account` uses `nav: false`. `/admin…` never joins the public rail.

Block kinds: `markdown` (CommonMark/GFM via marked + DOMPurify), `list`, `steps`, `hero`, `cta`. Multiple hero and cta blocks per page are allowed.

## Admin

`/admin/content` needs `page` Write. Create/update pages and blocks there. `page` Admin deletes a page (blocked while blocks remain). Scope model `page` is exported from `feature/pages/scopes.go`.

## Seed

```bash
# Local: govig dev must be running
govig seed-pages

# Cloud
govig seed-pages --project=YOUR_GCP_PROJECT
```

Inserts the seven docs (home, get-started, hosting, concepts, building, reference, operate) when the slug is missing. Re-run skips existing slugs. Seed text is `feature/pages/seed_data.go`. Local POST uses the bootstrap secret (`/_local/seed-pages`).

## Shell resolve order

Infrastructure → `/admin…` → `/account…` → other product mounts → CMS reader for `/` and other single-segment paths. Nested CMS paths are not claimed yet. Full mount rules: `docs/feature.md`.
