# Pages CMS

Split of work:

| Layer | Job |
|-------|-----|
| **API** (Go) | `SitePage` / `SiteBlock` schema, public `sitePage` / `sitePagesNav`, admin mutations |
| **Vite (`/govig`)** | Content admin at `/govig/content` edits pages and blocks |
| **Expo (`apps/mobile`)** | Renders blocks (`apps/mobile/src/ui/cms-blocks.tsx`). Home uses slug `home`; other published slugs use `/[slug]` |

Vite does not render CMS pages. Visiting `/` in the Vite shell redirects to `/govig`.

`feature/pages/schema.graphql` is in the live wire. Vite codegen includes `feature/pages/**` for Content admin. Scope model `page` is in the live catalog (`docs/authorization.md`).

## Contract

`sitePage(slug)`, `sitePagesNav`, and `publishedSitePageSlugs` are public. The latter lists published routes for Expo web, including pages hidden from navigation. A missing or unpublished page returns null. Slug `home` is the Expo home. Other slugs are one segment. Slug create rejects roots in `reservedSitePageRoots` (`govig`, `admin`, `account`, `graphql`, `tasks`, `assets`, and their `root-…` forms. The exact slugs `app`, `index`, and `404` are reserved for web routes).

`pages`, `pageBlocks`, page create/update, and block create/update/delete require `page` Write. Page deletion requires `page` Admin and an empty block list. `pageBlocks` defaults to published blocks and accepts `unpublished: true` to include drafts.

Block kinds: `markdown`, `list`, `steps`, `hero`, `cta`. Field rules are in `model/site_block.go`. Datastore stores one `PropsJSON` string, which Content admin edits in the block form.

Use **New page** in Content admin to create a draft from a title and slug. **Add markdown** creates a draft block. Save with **Published** checked to make the page or block public. A page also needs **Show in nav** to appear in Expo navigation. Changing the selected page loads that page's fields. Save errors appear beside the corresponding form and leave the entered values available to correct.

Local development and native fetch public content live. Deployed Expo web uses a build-time snapshot. Rebuild and deploy after publishing, changing, or unpublishing a page or block. Removing a page in Content takes effect on the web at the next release. Content shows this timing beside the page’s Published control.

Expo renders Markdown headings, emphasis, lists, quotes, code, tables, and links. Links can open app routes, HTTP(S) URLs, and email addresses. Raw HTML is ignored, images show their alt text, and standalone section anchors are unsupported.

Content admin has separate **Previous** and **Next** controls for pages and blocks. Selecting a page starts at its first block result. The public `sitePage` API reads every published block in order across Datastore batches.

## Seed

```bash
# Local: govig dev must be running
govig seed-pages

# Cloud
govig seed-pages --project=YOUR_GCP_PROJECT

# Replace starter pages that already exist
govig seed-pages --overwrite
govig seed-pages --overwrite --project=YOUR_GCP_PROJECT
```

Inserts the seven docs (home, get-started, hosting, concepts, building, reference, operate) when the slug is missing. Each page and its blocks commit in one transaction. A later run skips existing slugs and keeps edits. `--overwrite` replaces those seven pages and their blocks with the current seed. It does not change any other slug. The guide text includes `EXPO_ACCOUNT`. Seed text is `feature/pages/seed_data.go`. Local POST uses the bootstrap secret (`/_local/seed-pages`). The running API supplies that text, so restart `govig dev` after you change the seed file and before you overwrite.

For the Vite editor mount, see [Feature registration](feature.md#admin-page-mount).
