# Expo product app

`apps/mobile` is the client-facing Govig product app. It uses Expo Router, React Native, Metro, Tamagui, and `urql`. It renders published CMS pages from the API. Passwordless email OTP is on when `EXPO_ACCOUNT=on` in `config/<env>.env`. Set `EXPO_ACCOUNT=off` to hide Expo sign-in, account screens, and protected routes. Those URLs return to Home. Vite admin sign-in stays on. Shared Person/User model: `docs/account-flow.md`. CMS: `docs/pages.md`. Config: `docs/config.md`.

On phones, the header sits above a single scrolling column with a footer. The menu opens the navigation below the header. At 768 layout units and wider, the navigation opens in a collapsible left sidebar. It lists published CMS pages from `sitePagesNav`. When `EXPO_ACCOUNT` is `on`, it also shows account actions. The person button opens Sign in for guests and Profile for signed-in users.

Restart `govig dev` after you change `EXPO_ACCOUNT`. Expo reads that value when it starts. Rebuild the product site after you change it for stage or production.

## Develop

Use Node 26. Run `govig dev` from the repo root to start Go, Vite admin, and Expo together. If the Expo or GraphQL Codegen executable is missing, the CLI runs `npm ci` in `apps/mobile` before startup. It then runs `npm start -- --web --port 8081` in that directory, with a 3072 MB Node heap so the web bundle can pass Node's default limit. An existing `--max-old-space-size` in `NODE_OPTIONS` is left as set. Ctrl-C stops all three services.

Open `http://localhost:8081`. For Expo's interactive device and simulator workflow, use `npm start --prefix apps/mobile` with the dev backend running. Use a different port if `govig dev` already owns `8081`.

The app defaults to `http://localhost:8080/graphql`. For a device that cannot reach the developer machine at `localhost`, set `EXPO_PUBLIC_API_URL` to a reachable GraphQL endpoint before starting Expo. This value is public and includes `/graphql`. An Android emulator can use `http://10.0.2.2:8080/graphql` for the local API.

Expo web calls Go directly. The dev API allows `http://localhost:8081` through CORS. If you use another web origin, add it to `CORS_ORIGINS`. See [Runtime config](config.md).

On Linux, `ENOSPC` from a file watcher means the account reached its shared inotify limit. `govig dev` retries once. Go and Vite poll for source changes, and Expo serves the app with Fast Refresh disabled. Restart `govig dev` after changing Expo source. Run `npm run codegen` after changing a schema or an operation used by Vite, or restart `govig dev` to regenerate both clients.

To restore normal watching, free watches before starting `govig dev` again. Open the Govig folder in the editor. If the editor also watches a wider directory, exclude SDK installs and caches with `files.watcherExclude`, then reconnect the editor to release its existing watches.

## CMS pages

| Path | Call | Role |
| --- | --- | --- |
| `/` | `sitePage(slug: "home")` | Marketing / docs home |
| `/[slug]` | `sitePage(slug)` | Other published single-segment pages |

Blocks render in `apps/mobile/src/ui/cms-blocks.tsx` (`markdown`, `list`, `steps`, `hero`, `cta`). Seed with `govig seed-pages`. Edit at `/govig/content`.

## Session and OTP

These screens are present when `EXPO_ACCOUNT` is `on`. When it is `off`, `/account` and `/app` return to Home, and Expo does not restore a product session.

Account routes use a scrollable modal panel. When opened from a product page, Close returns to that page. A direct account link closes to Home. Escape also closes the panel on web.

| Path | Call | Role |
| --- | --- | --- |
| `/account/sign-in` | `sessionCodeRequest` | Email → send code |
| `/account/code` | `sessionCodeVerify` | Enter code; open session or go to register |
| `/account/register` | `signupTokenStatus`, `personCodeComplete` | Name when `needsName` |
| `/account/profile` | `person`, `sessions`, `sessionRevoke`, `sessionDelete` | Name/email, signed-in devices, sign out |

Expo registers a device when the user requests an OTP. It stores the ID in SecureStore on native and localStorage on web, and reuses it in the `X-Govig-Device-Id` header. Public browsing and session refresh never register a device. If registration fails, the user can try again. If the API returns `auth.device_unknown` for a stored ID, Expo registers a replacement and retries the code request once.

The profile marks the current device using the session ID in the access token.

The email and signup proof stay in memory for the open flow. Opening a code URL directly returns to Sign in. Opening a register URL directly asks the user to start sign-in again. The code field accepts pasted codes with separators, and a successful resend clears the old code.

Access token stays in memory. Refresh token is `expo-secure-store` on native and `localStorage` key `govig_refresh_token` on web. The `urql` client uses `@urql/exchange-auth`, refreshes with `sessionRefresh(refreshToken: …)`, and fetches with `credentials: "omit"` so Expo web does not send the Vite admin cookie. OTP mail task: `docs/otp-task.md`.

The shared product session provider restores the session at startup and exposes its status, retry, and sign-out through `useProductSession()`. The shell and account screens use this state. GraphQL shares the same in-flight refresh for the current token. An API rejection clears the session, while network and service errors leave it available for retry. When the session changes, the provider creates a fresh GraphQL cache. Sign-out clears the session and returns to Home through Expo Router.

## Signed-in product screens

These routes are included when `EXPO_ACCOUNT` is `on`. When it is `off`, a request for `/app` returns to Home.

Add authenticated screens under `apps/mobile/app/(signed-in)/app/`. For example, `account.tsx` serves `/app/account`, the **My account** entry in the product navigation. The layout waits for session restoration before mounting a screen. If the user is signed out, it opens the account flow and remembers the requested path and parameters. Successful sign-in or signup resumes that destination. Cancel returns Home. A temporary restore failure leaves the user on the protected route with a retry action.

The route guard controls what the app renders. Keep ownership and permission checks in the Go GraphQL resolvers. See [Authorization](authorization.md).

## Web SEO

The stage and production commands statically render each published CMS page into HTML. The title and lead supply the page title and description. The canonical origin comes from `EXPO_PUBLIC_SITE_URL`. Expo emits Open Graph and Twitter cards and the Home page emits WebSite structured data. Set `GOOGLE_SITE_VERIFICATION` if using Search Console HTML-tag verification.

Production emits `robots.txt` and an XML sitemap of indexable CMS pages. Staging, account routes, protected routes, and the 404 page use `noindex`. Hosting serves extensionless URLs and returns 404 for missing pages. Rebuild and deploy whenever published CMS content changes. See [Expo web release](deploy.md#expo-web-release).

## GraphQL and builds

`app/_layout.tsx` sets up Expo Router, Tamagui, and `urql`. `codegen.ts` reads the Go schema files and the app's GraphQL operations. Expo generates `src/gql/` before startup, type checking, and web export. After editing a schema or operation during a dev session, run `npm run codegen --prefix apps/mobile`. Regenerate the Vite client separately for shared schema changes.

```bash
npm run typecheck --prefix apps/mobile
npm run build:web --prefix apps/mobile
```

The direct npm export writes to `apps/mobile/dist/`. Supply `EXPO_PUBLIC_SITE_URL` and `EXPO_PUBLIC_API_URL` in the shell to test CMS prerendering locally. An export without the site origin is for preview only. For a stage or production release, use `govig build product stage` or `govig build product prod`. These commands validate the configured GraphQL endpoint and produce separate artifacts under `dist/product/`. See [Expo web release](deploy.md#expo-web-release).
