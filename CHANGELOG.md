# Changelog

## 0.2.0

Public Home is a pages CMS. Admin is a hub. Deploy is stage or prod.

- Pages CMS: `SitePage` / `SiteBlock`, `/admin/content`, and `govig seed-pages`. A fresh Datastore has no Home pitch until seed. Blocks: markdown, list, steps, hero, cta.
- Admin shell: `/admin` hub, Accounts at `/admin/accounts`, account overlays under `/account/…`. `/account` stays out of the public nav.
- Object storage: `service.PutObject` and `DeleteObject` when `OBJECT_BUCKET` is set. A domain mounts its own upload handler.
- `govig deploy stage` and `govig deploy prod`. Bare `govig deploy` prints usage and exits. `GCP_PROJECT` comes from `config/<env>.env`.
- `bootstrap-admin --password-reset`. Scope reads use `GetMulti`.
- In-repo `govig-stage-bot/` implements a request, runs local tests, and deploys stage only.
- Breaking: the old Home mounts are gone. `/persons` is `/admin/accounts`. Sign-in and the other account overlays moved under `/account/…`. Reinstall the `govig` CLI after pulling.

## 0.1.0

First Govig release: one App Engine project with a Go GraphQL API, Vite React shell, and feature-folder mounts.

- Account: register, verify, invite, password reset, email change, sessions, scopes, and Accounts admin
- `govig` CLI: `dev`, `build`, `deploy`, `bootstrap-admin`
- In-app Home docs, agent as-builts under `docs/`, MIT license
- CI: `go test ./...`, `npm run typecheck`, `npm run lint`, `npm test` (Vitest)
