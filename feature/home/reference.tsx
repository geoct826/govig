import { DocLink, DocPage, DocSection } from "./doc"

export function ReferencePage() {
  const commands = [
    {
      name: "govig dev",
      body: "Regenerate feature wire as needed. Ensure env/dev secrets. Start the App Engine development server and Vite.",
    },
    {
      name: "govig build",
      body: "Regenerate feature wire. Load config/prod.env. Build the Vite app into dist/app.",
    },
    {
      name: "govig deploy",
      body: "Build, require env/prod JWT keys, inject config/prod.env, and deploy app.yaml, queue.yaml, and cron.yaml. Does not create an admin.",
    },
    {
      name: "govig bootstrap-admin --email=…",
      body: "Create the first admin. Add --project=… for production Datastore.",
    },
  ]

  const terms = [
    {
      name: "Feature",
      body: "A domain folder under feature/ that the platform mounts.",
    },
    {
      name: "Scope",
      body: "A named permission model such as person, session, or scope.",
    },
    {
      name: "Person",
      body: "The account identity behind email and password.",
    },
    {
      name: "Session",
      body: "A signed-in device for a person after the mailbox is proved.",
    },
    {
      name: "Overlay path",
      body: "A URL that opens an account dialog over the current page.",
    },
    {
      name: "Wire",
      body: "Generated glue that joins feature schemas, scopes, and task mounts.",
    },
    {
      name: "Store",
      body: "Domain-only Datastore helpers and limits.",
    },
    {
      name: "Model",
      body: "Shared Datastore kinds other domains may look up.",
    },
    {
      name: "Section",
      body: "A non-link sidebar group label on FeaturePage.",
    },
    {
      name: "dev_appserver",
      body: "The App Engine local development server.",
    },
  ]

  return (
    <DocPage
      title="Reference"
      lead="Lookup for CLI commands, project paths, App Engine files, environment keys, GraphQL habits, API errors, task paths, and terms."
    >
      <DocSection title="CLI">
        <p>
          Install once with{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            go install ./cmd/govig
          </code>{" "}
          from this repository.
        </p>
        <ul className="space-y-4">
          {commands.map((cmd) => (
            <li key={cmd.name} className="flex flex-col gap-1">
              <code className="w-fit rounded bg-muted px-1.5 py-0.5 text-xs">
                {cmd.name}
              </code>
              <span>{cmd.body}</span>
            </li>
          ))}
        </ul>
      </DocSection>

      <DocSection title="Project layout">
        <ul className="list-disc space-y-1 pl-5">
          <li>feature/ — domains (pages, schema, tasks, store)</li>
          <li>
            src/ — Vite shell, client navigation (@/lib/navigate), and GraphQL
            client
          </li>
          <li>model/ — shared Datastore kinds</li>
          <li>service/ — middleware, JWT, logging, tasks</li>
          <li>config/ and env/ — runtime settings and secrets</li>
          <li>app.yaml, queue.yaml, cron.yaml, index.yaml — App Engine</li>
          <li>cmd/govig/ — CLI</li>
          <li>docs/ — agent as-builts (not the in-app docs)</li>
        </ul>
      </DocSection>

      <DocSection title="App Engine files">
        <ul className="list-disc space-y-1 pl-5">
          <li>app.yaml — runtime, handlers, env fallbacks</li>
          <li>queue.yaml — default and email push queues</li>
          <li>cron.yaml — scheduled task URLs</li>
          <li>index.yaml — Datastore composite indexes</li>
        </ul>
      </DocSection>

      <DocSection title="Environment">
        <p>
          Non-secret settings live in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/*.env
          </code>
          . Secrets live under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/*/</code>.
        </p>
        <ul className="list-disc space-y-1 pl-5">
          <li>PUBLIC_BASE_URL — site origin, no trailing slash</li>
          <li>CORS_ORIGINS — comma-separated allowlist, or *</li>
          <li>JWT_PRIVATE_KEY_PATH / JWT_PUBLIC_KEY_PATH</li>
          <li>TASK_QUEUE_SECRET_FILE</li>
          <li>SMTP2GO_API_KEY_FILE</li>
          <li>GA_MEASUREMENT_ID and GA_API_SECRET_FILE</li>
          <li>GOOGLE_ADS_ID and GOOGLE_ADS_CONVERSIONS</li>
          <li>GOOGLE_SITE_VERIFICATION</li>
        </ul>
      </DocSection>

      <DocSection title="GraphQL conventions">
        <ul className="list-disc space-y-1 pl-5">
          <li>Platform owns schema, Query, Mutation, and health</li>
          <li>Features extend Query and Mutation</li>
          <li>Descriptions must not contain braces</li>
          <li>List fields use limit, cursor, items, and next cursor</li>
          <li>Root fields classify as public, optional, or user in root auth</li>
        </ul>
      </DocSection>

      <DocSection title="API errors">
        <p>
          Client-facing GraphQL failures carry a message and extensions.code.
          Most failures use the same string for the log event and
          extensions.code. Opaque auth paths log a specific auth event and
          return cover code auth.error to the client. Resolvers use Fail for
          visible codes and FailOpaque when the client must not learn the real
          cause.
        </p>
      </DocSection>

      <DocSection title="Task paths">
        <p>Account mounts these task paths today.</p>
        <ul className="list-disc space-y-1 pl-5">
          <li>/tasks/register-email</li>
          <li>/tasks/resend-email</li>
          <li>/tasks/invite-email</li>
          <li>/tasks/forget-password-email</li>
          <li>/tasks/email-change</li>
          <li>/tasks/email-changed</li>
          <li>/tasks/expire-tokens</li>
        </ul>
        <p>
          Local bootstrap uses{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            /_local/bootstrap-admin
          </code>{" "}
          while govig dev runs.
        </p>
      </DocSection>

      <DocSection title="Glossary">
        <ul className="space-y-3">
          {terms.map((term) => (
            <li key={term.name} className="flex flex-col gap-1">
              <span className="font-medium">{term.name}</span>
              <span className="text-muted-foreground">{term.body}</span>
            </li>
          ))}
        </ul>
      </DocSection>

      <DocSection title="Related">
        <p>
          <DocLink href="/get-started">Get started</DocLink>
          {" · "}
          <DocLink href="/hosting">Hosting</DocLink>
          {" · "}
          <DocLink href="/building">Building</DocLink>
        </p>
      </DocSection>
    </DocPage>
  )
}
