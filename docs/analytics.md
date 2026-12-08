# Google Analytics (GA4), Ads, and Search Console

GA4 runs in Expo web on published CMS pages. The app sends a page view after the public page renders and on navigation to a different published page. The event uses the title and page URL without a query string or fragment. Account and protected routes have no explicit page views. When the public page loses focus to another route, the app disables its GA4 tag until an eligible page is active again.

## Config

| Variable | Role |
| --- | --- |
| `GA_MEASUREMENT_ID` | GA4 web stream ID (`G-…`). Empty disables GA4. |
| `GA_API_SECRET_FILE` | Path to the optional Measurement Protocol secret under `env/<env>/`. |
| `GOOGLE_ADS_ID` | Google Ads tag ID for Vite (`AW-…`). Empty disables the Ads tag. |
| `GOOGLE_ADS_CONVERSIONS` | Comma-separated `event:label` pairs for Vite Google Ads conversions. |
| `GOOGLE_SITE_VERIFICATION` | Search Console HTML-tag token. Empty omits verification markup. |

`govig dev` and `govig build product stage|prod` pass the stream ID to Expo as `EXPO_PUBLIC_GA_MEASUREMENT_ID`. Set that public variable in the shell for direct npm Expo commands. Use a separate stream for staging if you want to test without adding traffic to production reports. The Go API still reads `GA_MEASUREMENT_ID` and the optional secret file at runtime.

## Integrate GA4

1. Create or select a GA4 web data stream for the Expo product origin. Copy its measurement ID to `GA_MEASUREMENT_ID` in the matching config file.
2. In that stream’s Enhanced Measurement settings, turn off **Page changes based on browser history events**. Govig sends the page views itself. [Google Analytics manual page views](https://developers.google.com/analytics/devguides/collection/ga4/views?client_type=gtag)
3. Rebuild and publish Expo web. Open Home, then follow a CMS link. Check that each page appears once in GA4 Realtime or DebugView.
4. Optional: create a Measurement Protocol secret for the same stream. Save it in the file named by `GA_API_SECRET_FILE`.

## Integrate Google Ads

1. In Google Ads, copy the account tag id (`AW-…`). Set `GOOGLE_ADS_ID` in config. Restart/rebuild so Vite gets `VITE_GOOGLE_ADS_ID`.
2. On an eligible Vite path, `initAds` also runs `gtag('config', AW-…)`. An empty conversions map still loads the tag (remarketing / audiences).
3. Create a conversion action. Copy its label (the suffix after `AW-…/`).
4. Set `GOOGLE_ADS_CONVERSIONS` to `eventName:label` (comma-separated for several). Example: `sign_up:AbCdEf`.
5. On the client success path, call `trackEvent('eventName')` from `@/lib/analytics`. That sends an Ads `conversion` with `send_to: AW-…/label` when the name is in the map. No product call sites ship by default — add the call where the conversion actually happens.
6. Optional console path: GA4 Admin → Product links → Google Ads. Import GA4 key events as Ads conversions without `GOOGLE_ADS_CONVERSIONS`. Server `service.TrackEvent` stays Measurement Protocol only (GA4); it does not fire Ads `send_to` hits.

## Integrate Search Console

1. Add a URL-prefix or domain property in Search Console.
2. HTML-tag method: copy the verification **token** (meta `content` value only). Set `GOOGLE_SITE_VERIFICATION` in config. Vite’s `googleSiteVerification` plugin in [`vite.config.ts`](../vite.config.ts) injects `<meta name="google-site-verification">` into [`index.html`](../index.html) when the token is non-empty and safe (`[A-Za-z0-9_-]+`). Rebuild/restart, confirm the meta in page source, then finish verification in Search Console.
3. Or verify with DNS / another method Google offers (App Engine custom-domain ownership often goes through Search Console — see public `/hosting`).
4. In GA4 Admin → Product links, link the Search Console property. Organic query data then appears in GA4. That link does not create Ads conversions and needs no extra app config.

## Client id on GraphQL

After gtag assigns a client id, the Expo web client can send it as `X-GA-Client-Id` on its CMS queries while a public page is active. Middleware stores it on the request context as `service.GetGAClientID(ctx)`. CORS allows that header.

## Backend events

`service.TrackEvent(ctx, name, params)` posts one event to the Measurement Protocol (`mp/collect`) using the request’s client id, the configured measurement id, and the API secret. It no-ops when any of those is missing. Send failures are logged; they do not fail the GraphQL call. No resolvers call it yet — use it where a server-side event should stitch to the browser session.
