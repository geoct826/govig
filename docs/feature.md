# Feature registration

A domain is a folder. The platform mounts the folders it finds. Adding one does not edit `main.go`, `graphql/schema.graphql`, or `src/App.tsx`. Page and admin registration stay on globs; the shell already hosts the admin hub (do not fork that for a new domain).

Account, Jobs, and Pages contribute Go schema slices. Vite also has Admin and Home folders. CMS pages are GraphQL content for Expo (`feature/pages`, `docs/pages.md`); do not register those paths as Vite mounts. `feature/home/` registers no routes. Account owns the Account feature overview (`/govig/account`, `nav: false`), account dialogs under `/govig/account/…`, and the Accounts **admin** page (`/govig/accounts`). Admin hub is `feature/admin/` at `/govig`. Content admin is `/govig/content` (`page` Write).

## What a domain owns

```text
feature/<name>/schema.graphql   schema slice
feature/<name>/resolver.go      Resolver type, its methods, and the embedded schema
feature/<name>/scopes.go        scope model names this domain checks (var Scopes)
feature/<name>/tasks.go         Mount registers task paths
feature/<name>/task/            one file per handler, plus shared helpers for that domain
feature/<name>/store/           kinds, limits, and copy only that domain uses
feature/<name>/page.tsx         shell page component, when the domain has one
feature/<name>/mount.tsx        registers that page, an optional dialog, and overlay paths
feature/<name>/admin-page.tsx   primary admin screen
feature/<name>/*-admin-page.tsx additional admin screens
feature/<name>/header.tsx       header items, when the domain has any
feature/<name>/forms/           dialogs for that domain
src/                             Vite shell and client
```

`<name>` is the directory name, and the Go package name when the domain has Go files. A domain that joins the API declares `type Resolver struct{}`, `var Schema string` (the embed of `schema.graphql`), `var Scopes []string` (scope model names that domain uses with `require` / `scopeAllows`), and `func Mount(mux *http.ServeMux)`. A domain with no scope checks still exports `Scopes` (empty is fine). A domain with no tasks leaves `Mount` empty. Jobs declares `Scopes` and that empty `Mount` in `resolver.go`. It has no `scopes.go` or `tasks.go`. A page-only domain has no Go files. The wire includes a folder only when `schema.graphql` is present. Methods of `Resolver` are the GraphQL fields. Handlers live in the `task` subpackage so the resolver package can import their paths. `Mount` registers those paths. Use `service.MountJob` for tracked handlers or `service.Middleware` for plain handlers. Kinds a second domain would look up by user id stay in `model/`. Account keeps email-verification links, password hashes, mail copy, and its limits in `store`. `Person`, `User`, `Session`, `Scope`, `Device`, `Job`, `SitePage`, `SiteBlock`, `EmailAddress`, and the rate counter stay in `model/`. Refresh-session limits stay in `variables/limits.go`.

`go generate ./feature` writes `feature/wire_gen.go`. That file is committed. It concatenates each `Schema`, concatenates each `Scopes` into `ScopeModels`, registers that catalog with `model.SetKnownScopeModels` on init, wraps each `Resolver` so two types named `Resolver` can both be embedded, and calls each `Mount`. `govig dev` and `govig build` run the generate step before the app starts. While `govig dev` is running, it watches `feature/*/schema.graphql` and generates again when a domain folder is added or removed. The dev server rebuilds when `wire_gen.go` changes. Editing a schema that is already wired does not generate again.

## Scope catalog

Each wired domain lists the scope **model** names it authorizes on (account: `person`, `session`, `scope`, `device`; pages: `page`; jobs: `job`). `feature.ScopeModels()` is the full catalog. `model.ScopeSave` / `scopeCreate` reject a model that is not in that list (`unknown scope model`). Adding an Event domain that checks `require(..., "event", ...)` means exporting `var Scopes = []string{"event"}` in that package and regenerating the wire **before** that call; do not hand-edit a central allowlist in `main`. Permission levels are `PermNone` (0), `PermRead` (1), `PermWrite` (2), and `PermAdmin` (3). `ScopeSave` rejects any other int (`invalid scope permission`). After wiregen, `ScopesGetFromUserId` loads known scope keys with `GetMulti` (`docs/authorization.md`). Resolver helper habits and first-admin bootstrap are the same writeup.

`feature.Schema` parses in `main` against `feature.Root`. `feature.MountTasks` mounts domain handlers. Unregistered paths under `/tasks` return 404.

`service.Enqueue` and `service.DeleteTask` take a queue name. `queue.yaml` defines `default` and `email`, each at `5/s` with the same retries. Account mail passes `service.QueueEmail`, including OTP sends. `DeleteTask` uses that same queue, because a task name belongs to the queue it was added to. `service.QueueDefault` stays for work that is not mail. A new task on an existing queue does not edit `queue.yaml`. Schedules are `cron.yaml` (`docs/cron.md`). The queue details are `docs/task-queue.md`.

## Page mount

A domain registers its screens in `feature/<name>/mount.tsx`. `src/domain-mounts.ts` loads `feature/*/mount.tsx`. The shell adds each `page` and each entry in `pages` to the list. `App.tsx` renders each `Dialog`.

`page` / each `pages[]` entry is `{ path, label, order, Page }`. Optional `section` is a non-link sidebar group label; pages that share a section stay together. The sidebar nests a page under another page in the same section when its path is a registered parent path plus `/…` (for example `/docs/guide` under `/docs` when both are registered). Optional `nav: false` keeps the page routable but out of the Vite sidebar and footer (Account uses this). Optional `chrome: "bare"` skips header, sidebar, and padded footer. Export `pages` when a domain registers more than one Vite page; keep `page` for a single page. `signedIn: true` sends an anonymous viewer to `/govig/account/login` and remembers this page so the dialog closes back here. The shell asks `person` (and refreshes the cookie if needed) before it renders that page. A lower `order` sits higher in the list. The path breaks a tie. CMS pages render in Expo (`docs/pages.md`, `docs/public-docs.md`), not as Vite mounts. Account is `/govig/account` with `order` `60` and `nav: false`. Account prose follows the `asd-ste100` skill (`.cursor/skills/asd-ste100`).

`Dialog` and `overlayPaths` are optional. Account's dialog is the sign-in, register, and profile forms under `/govig/account/…`, and those paths are its overlay paths. The dialog components stay in `feature/<name>/forms/`. The shell remembers the page under a dialog, keeps it highlighted, and the dialog closes back to it (hybrid return: an admin underlay stays admin; a `/govig/account` underlay stays that path). A direct visit, with nothing remembered, returns `/govig`.

Go owns infrastructure endpoints and serves the Vite entry point for browser routes. The Vite shell matches mounted paths. Unknown `/govig/…` paths show a missing-page message. Other unmatched paths redirect to `/govig`. The Vite rail is mounts with `nav !== false`. In-app moves use client navigation (`docs/navigation.md`). Same-origin `<a>` clicks and `navigate()` update the path without a full document reload.

## Admin page mount

A domain admin screen is `feature/<name>/admin-page.tsx`. `src/domain-mounts.ts` loads both `feature/*/admin-page.tsx` and `feature/*/*-admin-page.tsx`. Each file registers one tool. It exports `{ path, label, order, Page, scopeModel, scopeMin }`. Optional `hub: true` marks the Admin hub at `/govig` (`feature/admin/`); the hub lists other admin pages the shell hands it (plus optional `blurb`). Optional `blurb` is the hub card description. When the signed-in caller has `scopeModel` permission at least `scopeMin` on a tool, the shell shows an **Admin** section at the **top** of the product sidebar with the hub and those tools. On `/govig…` paths the public sidebar is empty. Opening an admin URL still requires sign-in; below `scopeMin` with no other allowed tool the shell shows `action not allowed`; with another allowed tool it redirects to `/govig`. Shipped tools: Accounts at `/govig/accounts` (`person` PermRead), Devices at `/govig/device` (`device` PermAdmin), Content at `/govig/content` (`page` PermWrite), and Jobs at `/govig/jobs` (`job` PermRead). Permission meaning: `docs/authorization.md`.

## Header mount

A domain header is `feature/<name>/header.tsx`. It exports `Header`, `place`, and `order`. `src/domain-mounts.ts` loads `feature/*/header.tsx`. The brand link stays on the left and is not a domain header (links to `/govig`). Admin tools live in the sidebar Admin section, not in the header.

`place` is `middle` or `right`. In the middle, a lower `order` sits further left. On the right, a lower `order` sits further right, so `0` is the rightmost item and `1` is to its left. The feature folder name breaks a tie, with the earlier name further left. Account's header is the sign-in cluster, `place` `right`, `order` `0`.

## Schema slices

`graphql/schema.graphql` declares `schema { query: Query, mutation: Mutation }`, `Query.health`, `Mutation.health`, and `HealthDetail`. Both health fields use `graphql.Resolver.Health`. Domain files do not repeat those.

A domain adds query fields with `extend type Query` and mutation fields with `extend type Mutation`. A domain does not declare `type Mutation` or `extend schema`.

`feature.Schema` places `extend` blocks after every type definition, so a slice that only extends `Mutation` still parses when its directory name sorts first. Descriptions in a feature schema do not contain `{` or `}`.

The Vite client is generated from `graphql/schema.graphql` and `feature/*/schema.graphql` (`codegen.ts`). `npm run dev` generates it, then keeps codegen watching those files and the operation documents. Vite reloads the generated client. A document that names a field the composed schema does not have fails that generation.

## Collection queries

A query that returns the rows of a kind is a page. The GraphQL field takes `limit` and `cursor` and returns a type with `items` and `nextCursor`. An empty `nextCursor` means this page is the last. Omit `limit`, or pass a value below 1, and the size is `variables.PageLimitDefault` (25). A limit above `variables.PageLimitMax` (100) is cut to 100. A cursor that does not decode returns `invalid cursor`.

Order the query by a stable property, then `__key__`. When the query requires a composite index, add it above the `AUTOGENERATED` marker in `index.yaml`. Datastore uses the key as the default tie-breaker for ascending indexes. Call `model.ApplyPage`, then `model.ReadPage`. `persons` does this in `model.PersonsPage`. Do not call `GetAll` on a kind with no limit.

When the page needs a related entity and the key name is already known, load those keys with one `GetMulti`. `model.UsersByPersonId` does this for the user id on each person. The user key name is `personId-personId`, the same name `UserSave` writes. A missing entity leaves that value empty. Do not query once per row.

A lookup for one parent, such as the sessions for one user, is not this page.

## Adding a domain

1. Add `feature/<name>/`. Add `schema.graphql`, `resolver.go`, `scopes.go` (`var Scopes`), and `tasks.go` when the domain joins the API. Handlers go in `feature/<name>/task/`. Mail uses `service.QueueEmail`; other work uses `service.QueueDefault`. List every scope model name that domain will check in `Scopes` before the first call.
2. Follow the same-PR auth checklist in `docs/authorization.md` (root-field class, scope helpers, `service.Fail`).
3. Add customer screens in Expo (`apps/mobile`) when needed. Add `feature/<name>/mount.tsx` only for a Vite screen or overlay. Export `page` or `pages` (with `order`; optional `section`, `nav`, `chrome`; `signedIn: true` when required), optional `Dialog` / `overlayPaths`, optional `admin-page.tsx`, optional `header.tsx`. Do not add CMS routes as Vite mounts; edit CMS in Content and render in Expo (`docs/pages.md`). Account is `/govig/account` order `60` with `nav: false` and `/govig/account/…` dialogs; Account’s header is `right` order `0`.
4. Place signed-in Expo screens under `apps/mobile/app/(signed-in)/app/` to reuse session restoration and sign-in return. See [Signed-in product screens](product-app.md#signed-in-product-screens).
5. Run `go generate ./feature` for a new schema folder and regenerate both clients with `npm run codegen` and `npm run codegen --prefix apps/mobile`. Commit changes to `feature/wire_gen.go` and Vite’s `src/gql/` alongside the sources. Expo’s `apps/mobile/src/gql/` is generated locally and ignored by Git.

Do not edit `main.go`, `graphql/schema.graphql`, or `App.tsx` to register a domain. Do not add a sample domain to prove the seam. Account and pages are the dstest proofs. A kind that Puts or pages gets a `dstest` test (`docs/testing.md`). New tasks: `docs/task-queue.md`. Deploy: `docs/deploy.md`. Object uploads: `docs/storage.md`.
