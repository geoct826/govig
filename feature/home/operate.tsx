import { DocLink, DocPage, DocSection } from "./doc"

export function OperatePage() {
  return (
    <DocPage
      title="Operate"
      lead="How a Govig app logs, caches, measures traffic, tests, and fails in common ways."
    >
      <DocSection title="Logging">
        <p>
          Each request writes one JSON line shaped for Cloud Logging.
          Middleware logs method, path, status, auth, and related fields.
          GraphQL lines may include the operation name and error codes. Do not
          log passwords, raw tokens, or full mail bodies.
        </p>
      </DocSection>

      <DocSection title="Cache">
        <p>
          Memcache stores short-lived access grants and scope lists. Cache
          misses fall back to Datastore. Flushing Memcache can increase
          Datastore reads until entries refill. See{" "}
          <DocLink href="/hosting">Hosting</DocLink> for the Memcache role on
          App Engine.
        </p>
      </DocSection>

      <DocSection title="Analytics">
        <p>
          Config keys connect GA4, optional Google Ads, and Search Console. An
          empty value keeps that product off. Pages with signedIn and admin
          pages do not load gtag. Account overlays stay public for measurement.
          Search Console meta applies on every path when you set the token.
        </p>
        <ul className="list-disc space-y-1 pl-5">
          <li>
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              GA_MEASUREMENT_ID
            </code>{" "}
            and optional{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              GA_API_SECRET_FILE
            </code>{" "}
            — public page views and server{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              TrackEvent
            </code>
          </li>
          <li>
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              GOOGLE_ADS_ID
            </code>{" "}
            and{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              GOOGLE_ADS_CONVERSIONS
            </code>{" "}
            (
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              eventName:label
            </code>
            ) — Ads gtag and conversion labels for{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              trackEvent
            </code>
          </li>
          <li>
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              GOOGLE_SITE_VERIFICATION
            </code>{" "}
            — Search Console HTML tag token
          </li>
        </ul>
        <p>
          Key names also appear under{" "}
          <DocLink href="/reference">Reference</DocLink>.
        </p>
      </DocSection>

      <DocSection title="Testing">
        <p>
          Run{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            go test ./...
          </code>{" "}
          from the repository root. In-memory tests always run. Tests that Put
          to Datastore start a local App Engine API server and need
          dev_appserver.py, same as{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">govig dev</code>
          .
        </p>
      </DocSection>

      <DocSection title="Troubleshooting">
        <ul className="list-disc space-y-3 pl-5">
          <li>
            <strong className="font-medium">govig dev fails on Python cgi</strong>
            <p className="mt-1">
              Install python3-legacy-cgi on Python 3.13+.
            </p>
          </li>
          <li>
            <strong className="font-medium">Datastore emulator needs Java</strong>
            <p className="mt-1">Use Java 25 or newer.</p>
          </li>
          <li>
            <strong className="font-medium">Runtime rejected</strong>
            <p className="mt-1">
              Stay on Go 1.25 and App Engine runtime go125.
            </p>
          </li>
          <li>
            <strong className="font-medium">bootstrap-admin fails</strong>
            <p className="mt-1">
              Keep govig dev running for local bootstrap.
            </p>
          </li>
          <li>
            <strong className="font-medium">Missing JWT keys on deploy</strong>
            <p className="mt-1">
              Place private.key and public.key under env/prod/.
            </p>
          </li>
          <li>
            <strong className="font-medium">Wrong live origin</strong>
            <p className="mt-1">
              Set PUBLIC_BASE_URL and CORS_ORIGINS to the canonical host, then
              redeploy.
            </p>
          </li>
          <li>
            <strong className="font-medium">Task returns the SPA HTML</strong>
            <p className="mt-1">
              The task path is not mounted. Register it from the domain Mount.
            </p>
          </li>
          <li>
            <strong className="font-medium">Accounts admin denied</strong>
            <p className="mt-1">
              Sign in as a person with person Read or higher. Create the first
              admin with bootstrap-admin when none exists.
            </p>
          </li>
          <li>
            <strong className="font-medium">CORS errors</strong>
            <p className="mt-1">
              Align the browser origin with CORS_ORIGINS.
            </p>
          </li>
        </ul>
      </DocSection>

      <DocSection title="Related">
        <p>
          <DocLink href="/hosting">Hosting</DocLink>
          {" · "}
          <DocLink href="/get-started">Get started</DocLink>
          {" · "}
          <DocLink href="/reference">Reference</DocLink>
        </p>
      </DocSection>
    </DocPage>
  )
}
