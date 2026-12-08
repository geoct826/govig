# Testing

As built. `go test ./...` is the suite. Two layers: in-memory for rules, App Engine Datastore for Puts. Local `govig bootstrap-admin` talks to a running `govig dev` (App Engine file store), not the Cloud Datastore emulator.

## In memory

Pure functions, schema, middleware, and HTTP 403s stay on `context.Background` and `httptest`. Keep pure account rules such as password validation, token parsing, session classification, and rate-counter math in memory. Use Datastore for account mutation and persistence coverage.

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

A new kind that Saves or pages gets a `dstest` test next to it. Account mutations whose contract is a row call the Go method with a user id and ResponseWriter on that context. Vite stays out. Mail tasks use a fake `helper.EmailSender` (no Bird call).

Representative coverage: OTP and signup status (`feature/account/mutation_test.go`, `feature/account/signup_token_status_test.go`), job outcomes and retry (`feature/jobs/resolver_test.go`), unique email and paging (`model/person_test.go`); User/Scope/Session/PersonSaveEmail (`model/persist_test.go`); ScopeSave then immediate `ScopesGetFromUserId` without sleep (`TestScopesGetFromUserIdImmediate`); register, restart (including verified), login (including unverified), refresh, sign-out, verify, resend, invite, password, forget, email change, scopeCreate (`feature/account/mutation_test.go`); bootstrap-admin create/elevate (`feature/account/bootstrap_test.go`); unpublished `sitePage` null; page create/update/delete and block CRUD; nav and admin lists (`feature/pages/resolver_test.go`); SitePagesNav/SiteBlocksPage (`model/site_page_test.go`); seed-pages skip and overwrite (`feature/pages/seed_test.go`); cloud seed insert/skip-by-slug and local HTTP seed (`cmd/govig/seed_pages_test.go`); PutObject/DeleteObject via fake GCS (`service/storage_test.go`); UserScopes memcache round-trip (`cache/access_ds_test.go`); MintPending/Usable/Open (`feature/account/store/email_verification_ds_test.go`); memcache access grant (`cache/access_ds_test.go`); expire-tokens deletes an expired session (`feature/account/task/expire_tokens_ds_test.go`); mail mint/send/clear and send-failure keep-pending via fake `EmailSender` (`feature/account/task/mail_ds_test.go`). In-memory account tests stay for rules.

`dstest` sets `PYTHONPATH` to `dev/python` (sqlite placeholders) and looks up `dev_appserver.py` the same way `govig dev` does. It does not start the Java Cloud Datastore emulator.

## Frontend

`npm test` runs Vitest (`vitest run`, jsdom) on `src/**/*.test.ts`, `feature/**/*.test.ts`, and `apps/mobile/**/*.test.ts`. Cover shell helpers in `src/lib/` (overlay return path, navigate, session token helpers, GraphQL client smoke, error text, scopes, nav tree, ads conversion parse). The Expo account navigation test uses a mocked router to check where a modal returns. The account contract is tested in Go (`go test`). Stage-bot suite `all` includes `vitest` (`npm test`).

## CI

`.github/workflows/ci.yml` runs on push and pull request:

- `go test ./...` with Go 1.25, Java 25, and the Cloud SDK App Engine / Datastore components (same `dev_appserver.py` path `dstest` needs locally)
- `npm ci`, then `npm run typecheck`, `npm run lint`, and `npm test`
- `npm ci --prefix apps/mobile` and `npm run typecheck --prefix apps/mobile` for Expo and its generated GraphQL client
- Production Vite build and Expo web export, followed by export checks and three Chromium smoke tests. The separate browser harness runs only with the `browser_smoke` build tag via `npm run test:smoke`.

## Browser smoke tests

`npm run test:smoke` runs Playwright with production frontend bundles against the real Go GraphQL handler and an isolated App Engine test Datastore. The admin and Expo run on separate loopback origins, so Expo requests exercise CORS. The harness creates a temporary admin, a product reader, and a real OTP fixture. It uses no cloud credentials and sends no email.

1. Sign in to Govig admin, create a draft page and Markdown block, and publish them. Check the public API returns the newly published content.
2. Open an unknown Expo URL and check it returns 404. Navigate from the exported Home page to another published page. Intercept the Google tag and check the two page views and the absence of an account page view.
3. Open a protected Expo URL, sign in with the OTP, and reload. Expo refreshes the session through Go and returns to the same signed-in screen. Signing out from Profile returns Home in the same browser document. The smoke export does not set `EXPO_ACCOUNT`, so the Expo account flow stays on for this test.

The export check reads the generated HTML and sitemap directly. It checks canonical markup, draft exclusion, and noindex on private routes. Run just that check with `go test -tags browser_smoke -run '^TestBrowserSmoke$/^SEO$' .`.

From the repo root, with the [local toolchain](../README.md#setting-up-the-development-environment) installed:

```bash
npm ci
npm ci --prefix apps/mobile
npx playwright install --with-deps --only-shell chromium
npm run build
npm run test:smoke
```

## Not this harness

Live Bird mail, deployed sites, and physical devices. Task handlers keep 403 / invalid-form tests. Mail happy paths use a fake `EmailSender` and Datastore. Expire-tokens has a Datastore delete proof.
