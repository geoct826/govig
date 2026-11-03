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

A new kind that Saves or pages gets a `dstest` test next to it. Account mutations whose contract is a row call the Go method with a user id and ResponseWriter on that context. Mail send and Vite stay out.

Proofs: unique email and paging (`model/person_test.go`); User/Scope/Session/PersonSaveEmail (`model/persist_test.go`); register, restart (including verified), login (including unverified), refresh, sign-out, verify, resend, invite, password, forget, email change, scopeCreate (`feature/account/mutation_test.go`); bootstrap-admin create/elevate (`feature/account/bootstrap_test.go`); memcache access grant (`cache/access_ds_test.go`); expire-tokens deletes an expired session (`feature/account/task/expire_tokens_ds_test.go`). In-memory account tests stay for rules.

`dstest` sets `PYTHONPATH` to `dev/python` (sqlite placeholders) and looks up `dev_appserver.py` the same way `govig dev` does. It does not start the Java Cloud Datastore emulator.

## Frontend

`npm test` runs Vitest (`vitest run`, jsdom) on `src/**/*.test.ts` and `feature/**/*.test.ts`. Cover shell helpers in `src/lib/` (overlay return path, GraphQL error text, scopes, nav tree, ads conversion parse). Account UI stays untested here; Account contract stays on Go (`go test`). No Playwright.

## CI

`.github/workflows/ci.yml` runs on push and pull request:

- `go test ./...` with Go 1.25, Java 25, and the Cloud SDK App Engine / Datastore components (same `dev_appserver.py` path `dstest` needs locally)
- `npm ci`, then `npm run typecheck`, `npm run lint`, and `npm test`

## Not this harness

SMTP send and Playwright. Task handlers still have 403 / invalid-form tests; expire-tokens also has a Datastore delete proof.
