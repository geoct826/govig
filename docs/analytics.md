# Google Analytics (GA4), Ads, and Search Console

When `GA_MEASUREMENT_ID` is set, the SPA loads gtag on **public** URLs and sends a page view. Client navigation (`docs/navigation.md`) also sends a GA4 `page_view` on each public in-app move. Empty measurement id keeps GA4 off (local default). Optional Google Ads and Search Console keys follow the same empty-means-off pattern. Public operator description lives on `/operate`.

## Public vs signed-in

A path that matches a feature `page` with `signedIn: true`, or any registered admin path, does not load gtag. Every other URL does, including CMS Home pages and account overlays (`/account/sign-in`, `/account/register`, and the rest). New domains inherit this from the mount flag; no per-page script. Search Console verification meta is in `index.html` for every path when configured (not gated by signed-in).

## Config

| Variable | Role |
| --- | --- |
| `GA_MEASUREMENT_ID` | GA4 stream id (`G-…`). Non-secret. Empty = off. |
| `GA_API_SECRET_FILE` | Path to Measurement Protocol API secret under `env/<env>/` (gitignored). |
| `GOOGLE_ADS_ID` | Google Ads id (`AW-…`). Empty = no Ads gtag config. |
| `GOOGLE_ADS_CONVERSIONS` | Comma list `event:label` (label is the suffix after `AW-…/`). Example: `sign_up:AbCdEf`. Empty = Ads tag only (remarketing); no conversion hits. |
| `GOOGLE_SITE_VERIFICATION` | Search Console HTML-tag token. Empty = no meta. |

`govig dev` and `govig build` copy those non-secret ids into `VITE_*` for the Vite app (`cmd/govig` `viteEnv`). The Go service reads `GA_MEASUREMENT_ID` and the API secret file at runtime. Paths are `docs/config.md`.

## Integrate GA4

1. Create a GA4 property and a Web data stream for the site origin. Copy the Measurement ID (`G-…`).
2. Set `GA_MEASUREMENT_ID` in `config/prod.env` / `config/stage.env` (or `config/dev.env` for local).
3. Optional: create a Measurement Protocol API secret on the stream. Write the secret to the file named by `GA_API_SECRET_FILE` (gitignored under `env/<env>/`).
4. Deploy or restart `govig dev` so Vite gets `VITE_GA_MEASUREMENT_ID`. Open a public URL and confirm a page view in GA4 Realtime.
5. Code: [`src/lib/analytics.ts`](../src/lib/analytics.ts) `initAnalytics` loads gtag and configs the measurement id. Client id flows to GraphQL as below.

## Integrate Google Ads

1. In Google Ads, copy the account tag id (`AW-…`). Set `GOOGLE_ADS_ID` in config. Restart/rebuild so Vite gets `VITE_GOOGLE_ADS_ID`.
2. On a public path, `initAnalytics` also runs `gtag('config', AW-…)`. An empty conversions map still loads the tag (remarketing / audiences).
3. Create a conversion action. Copy its label (the suffix after `AW-…/`).
4. Set `GOOGLE_ADS_CONVERSIONS` to `eventName:label` (comma-separated for several). Example: `sign_up:AbCdEf`.
5. On the client success path, call `trackEvent('eventName')` from `@/lib/analytics`. That sends a GA4 `event` when measurement id is set, and an Ads `conversion` with `send_to: AW-…/label` when the name is in the map. No product call sites ship by default — add the call where the conversion actually happens.
6. Optional console path: GA4 Admin → Product links → Google Ads. Import GA4 key events as Ads conversions without `GOOGLE_ADS_CONVERSIONS`. Server `service.TrackEvent` stays Measurement Protocol only (GA4); it does not fire Ads `send_to` hits.

## Integrate Search Console

1. Add a URL-prefix or domain property in Search Console.
2. HTML-tag method: copy the verification **token** (meta `content` value only). Set `GOOGLE_SITE_VERIFICATION` in config. Vite’s `googleSiteVerification` plugin in [`vite.config.ts`](../vite.config.ts) injects `<meta name="google-site-verification">` into [`index.html`](../index.html) when the token is non-empty and safe (`[A-Za-z0-9_-]+`). Rebuild/restart, confirm the meta in page source, then finish verification in Search Console.
3. Or verify with DNS / another method Google offers (App Engine custom-domain ownership often goes through Search Console — see public `/hosting`).
4. In GA4 Admin → Product links, link the Search Console property. Organic query data then appears in GA4. That link does not create Ads conversions and needs no extra app config.

## Client id on GraphQL

After gtag assigns a client id, the urql client sends it as `X-GA-Client-Id` on `/graphql`. Middleware stores it on the request context as `service.GetGAClientID(ctx)`. CORS allows that header.

## Backend events

`service.TrackEvent(ctx, name, params)` posts one event to the Measurement Protocol (`mp/collect`) using the request’s client id, the configured measurement id, and the API secret. It no-ops when any of those is missing. Send failures are logged; they do not fail the GraphQL call. No resolvers call it yet — use it where a server-side event should stitch to the browser session.
