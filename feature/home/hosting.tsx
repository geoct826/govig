import { DocLink, DocPage, DocSection } from "./doc"

export function HostingPage() {
  return (
    <DocPage
      title="Hosting"
      lead="Govig runs on Google App Engine Standard with the Go runtime go125. The product uses App Engine APIs for data, cache, queues, and cron."
    >
      <DocSection title="What App Engine provides">
        <ul className="list-disc space-y-1 pl-5">
          <li>Cloud Datastore for entities</li>
          <li>Memcache for short-lived grants and scope lists</li>
          <li>Push task queues named default and email</li>
          <li>Cron schedules that call task URLs</li>
          <li>Static file handlers for the built Vite assets</li>
        </ul>
        <p>
          The default service stays on App Engine APIs. This layout has one
          default service and no supported path outside App Engine.
        </p>
      </DocSection>

      <DocSection title="app.yaml">
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">app.yaml</code>{" "}
          sets the Go runtime, serves{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/assets</code>{" "}
          and other static files from{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">dist/app</code>,
          and sends every other URL to the Go app. The Go app serves GraphQL,
          task paths, and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            index.html
          </code>{" "}
          for page routes. A task path that is not mounted returns that HTML
          with status 200.
        </p>
      </DocSection>

      <DocSection title="Local App Engine">
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">govig dev</code>{" "}
          starts the App Engine development server and the Vite app together. It
          regenerates feature wire when a domain schema appears or disappears,
          loads{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/dev.env
          </code>
          , and ensures{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/dev/</code>{" "}
          secrets. Vite proxies{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/graphql</code>{" "}
          to the API.
        </p>
        <ul className="list-disc space-y-1 pl-5">
          <li>
            App:{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              http://localhost:5173
            </code>
          </li>
          <li>
            API:{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              http://localhost:8080
            </code>
          </li>
          <li>
            App Engine admin:{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              http://localhost:8000
            </code>
          </li>
        </ul>
        <p>
          Local Datastore uses the development server file store. Install and
          first-admin steps live under{" "}
          <DocLink href="/get-started">Get started</DocLink>.
        </p>
      </DocSection>

      <DocSection title="Cloud Datastore">
        <p>
          Shared kinds such as Person, User, Session, and Scope live under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">model/</code>.
          Domain-only copy and limits live under that domain&apos;s{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">store/</code>.
          Composite indexes are declared in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            index.yaml
          </code>
          . Production uses the project Datastore. Bootstrap the first admin
          against the store you mean to use.
        </p>
      </DocSection>

      <DocSection title="Task queues and cron">
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            queue.yaml
          </code>{" "}
          defines{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">default</code>{" "}
          and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">email</code>.
          Mail uses email. Other work uses default. Each domain registers task
          paths in Mount. Handlers check that the request came from the queue
          (and the task secret when configured).
        </p>
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">cron.yaml</code>{" "}
          schedules GET requests to task paths. Today the schedule hits the
          expire-tokens task every 24 hours. Cron does not send the task-queue
          secret. Handlers that cron may call accept a cron request or a queue
          request.
        </p>
      </DocSection>

      <DocSection title="Memcache">
        <p>
          App Engine Memcache holds short-lived access grants and scope lists.
          Cache entries speed repeated authorization checks. Treat Memcache as
          ephemeral. Datastore remains the source of truth for people, sessions,
          and scopes.
        </p>
      </DocSection>

      <DocSection title="Deploy">
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig deploy
          </code>{" "}
          builds the Vite app and deploys{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">app.yaml</code>,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            queue.yaml
          </code>
          , and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">cron.yaml</code>.
          It uploads the Go service,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>,
          and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">dist/app</code>.
          It leaves Vite source and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/dev/</code>{" "}
          out of the upload. It does not create an admin. Each deploy creates an
          App Engine version. Traffic moves to the new version by default.
        </p>
        <p>
          Before deploy, place JWT keys and other secrets under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>,
          set the live origin in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/prod.env
          </code>
          , and sign gcloud into a project that already has an App Engine
          application. See <DocLink href="/reference">Reference</DocLink> for
          CLI and environment keys.
        </p>
      </DocSection>

      <DocSection title="Secrets and the live origin">
        <p>
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/dev.env
          </code>{" "}
          and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/prod.env
          </code>{" "}
          hold origin, CORS, and secret paths.{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/dev/</code>{" "}
          and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>{" "}
          hold JWT keys, the task secret, the mail key, and related secrets.
          Deploy uploads{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>{" "}
          only.
        </p>
        <ul className="list-disc space-y-1 pl-5">
          <li>
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              PUBLIC_BASE_URL
            </code>{" "}
            — canonical origin, no trailing slash (mail links, JWT issuer, logs)
          </li>
          <li>
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              CORS_ORIGINS
            </code>{" "}
            — browser origins allowed to call GraphQL
          </li>
        </ul>
        <p>
          A custom hostname maps in App Engine custom domains, then those two
          values must match that hostname before you redeploy. Pick one
          canonical host so mailed links stay consistent.
        </p>
      </DocSection>

      <DocSection title="Related">
        <p>
          <DocLink href="/get-started">Get started</DocLink>
          {" · "}
          <DocLink href="/concepts">Concepts</DocLink>
          {" · "}
          <DocLink href="/operate">Operate</DocLink>
        </p>
      </DocSection>
    </DocPage>
  )
}
