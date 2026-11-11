# Testing

As built. `go test ./...` is the suite. Two layers: in-memory for rules, App Engine Datastore for Puts. Local `govig bootstrap-admin` talks to a running `govig dev` (App Engine file store), not the Cloud Datastore emulator.

## In memory

Pure functions, schema, middleware, and HTTP 403s stay on `context.Background` and `httptest`. Account tests in `feature/account` are this layer: password rules, token parse, session classify, rate-counter math. Do not move them onto Datastore.

A branch that fails before I/O stays here.

## Datastore

Code that Puts, Gets, queries, or runs a transaction uses `dstest.Context`. That starts one local App Engine API server per `go test` process (`aetest`, strongly consistent) and gives each test its own Datastore namespace. Missing `dev_appserver.py` fails the test; it does not skip. A package that calls `Context` needs `func TestMain(m *testing.M) { os.Exit(dstest.Main(m)) }` so the API server exits.

```go
ctx := dstest.Context(t)
err := model.PersonSave(ctx, person)

ctx = context.WithValue(ctx, service.UserIdKey, userId) // resolvers that call GetUserId
_, err = (&account.Resolver{}).PersonUpdate(ctx, args)
```

Call the Go method. Do not POST `/graphql`. Do not copy kinds onto `cloud.google.com/go/datastore` for tests. `dstest` does not import `service` (that cycle would break `cache` tests).

`go test ./feature/account` does not load `feature/` (wiregen), so that package’s `TestMain` calls `model.SetKnownScopeModels(Scopes)` before tests that `ScopeSave`.

A new kind that Saves or pages gets a `dstest` test next to it. Account mutations whose contract is a row call the Go method with a user id and ResponseWriter on that context. Vite stays out. Mail tasks use a fake `helper.EmailSender` (no SMTP).

Proofs: unique email and paging (`model/person_test.go`); User/Scope/Session/PersonSaveEmail (`model/persist_test.go`); ScopeSave then immediate `ScopesGetFromUserId` without sleep (`TestScopesGetFromUserIdImmediate`); register, restart (including verified), login (including unverified), refresh, sign-out, verify, resend, invite, password, forget, email change, scopeCreate (`feature/account/mutation_test.go`); bootstrap-admin create/elevate (`feature/account/bootstrap_test.go`); unpublished `sitePage` null; page create/update/delete and block CRUD; nav and admin lists (`feature/pages/resolver_test.go`); SitePagesNav/SiteBlocksPage (`model/site_page_test.go`); seed-pages skip (`feature/pages/seed_test.go`); cloud seed insert/skip-by-slug and local HTTP seed (`cmd/govig/seed_pages_test.go`); PutObject/DeleteObject via fake GCS (`service/storage_test.go`); UserScopes memcache round-trip (`cache/access_ds_test.go`); MintPending/Usable/Open (`feature/account/store/email_verification_ds_test.go`); CMS block render (`feature/pages/render.test.ts`); memcache access grant (`cache/access_ds_test.go`); expire-tokens deletes an expired session (`feature/account/task/expire_tokens_ds_test.go`); mail mint/send/clear and send-failure keep-pending via fake `EmailSender` (`feature/account/task/mail_ds_test.go`). In-memory account tests stay for rules.

`dstest` sets `PYTHONPATH` to `dev/python` (sqlite placeholders) and looks up `dev_appserver.py` the same way `govig dev` does. It does not start the Java Cloud Datastore emulator.

## Frontend

`npm test` runs Vitest (`vitest run`, jsdom) on `src/**/*.test.ts` and `feature/**/*.test.ts`. Cover shell helpers in `src/lib/` (overlay return path, navigate, session token helpers, GraphQL client smoke, error text, scopes, nav tree, ads conversion parse) and CMS block render. Account UI stays untested here; Account contract stays on Go (`go test`). No Playwright. Stage-bot suite `all` includes `vitest` (`npm test`).

## CI

`.github/workflows/ci.yml` runs on push and pull request:

- `go test ./...` with Go 1.25, Java 25, and the Cloud SDK App Engine / Datastore components (same `dev_appserver.py` path `dstest` needs locally)
- `npm ci`, then `npm run typecheck`, `npm run lint`, and `npm test`

## Not this harness

Live SMTP and Playwright. Task handlers keep 403 / invalid-form tests; mail happy paths use a fake `EmailSender` and Datastore; expire-tokens has a Datastore delete proof.
