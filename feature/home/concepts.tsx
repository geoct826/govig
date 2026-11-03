import { DocLink, DocPage, DocSection } from "./doc"

export function ConceptsPage() {
  return (
    <DocPage
      title="Concepts"
      lead="Core ideas behind Govig apps on App Engine: domains, GraphQL, data, sessions, permissions, background work, and config."
    >
      <DocSection title="Features">
        <p>
          A feature is a domain folder under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            feature/
          </code>
          . The platform mounts the folders it finds. A domain can own product
          pages, optional dialog overlays, header items, an admin page, and a
          GraphQL schema slice with resolvers and task handlers when it joins
          the API.
        </p>
        <p>
          A domain can be page-only. Home is page-only. Account joins the API
          and registers mail tasks. You do not edit{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">main.go</code>,
          the platform GraphQL schema, or the shell entry to add a domain.
        </p>
        <p>
          When{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            schema.graphql
          </code>{" "}
          exists, go generate writes the wire file.{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">govig dev</code>{" "}
          and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig build
          </code>{" "}
          run that step. Adding or removing a domain schema while{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">govig dev</code>{" "}
          runs rewires the Go service.
        </p>
      </DocSection>

      <DocSection title="GraphQL">
        <p>
          The API is GraphQL at{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/graphql</code>.
          The platform schema declares Query, Mutation, and health. A domain
          adds fields with extend type Query and extend type Mutation. Do not
          redeclare those types in a feature file.
        </p>
        <p>
          The Vite app generates its TypeScript client from the same schema
          files and from operation documents.
        </p>
      </DocSection>

      <DocSection title="Data model">
        <p>
          Entities live in Cloud Datastore. Kinds a second domain would look up
          by user id belong in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">model/</code>.
          Account keeps email-verification links, password hashes, and its
          limits in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">store/</code>.
        </p>
      </DocSection>

      <DocSection title="Sessions">
        <p>
          A session starts only after the mailbox is proved. Sign-in creates a
          session for that person on that device. The browser holds a
          short-lived access token. A refresh cookie renews access without
          storing the password again.
        </p>
        <p>
          Sign out ends this device. Signing out everywhere ends every session
          for that person. See <DocLink href="/account">Account</DocLink> for
          the user-facing flows.
        </p>
      </DocSection>

      <DocSection title="Authorization">
        <p>
          Product permissions use scope models and levels Read, Write, and
          Admin. Accounts admin at{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/persons</code>{" "}
          needs person Read or higher. Write unlocks invite. Admin unlocks
          cross-user edits the screen allows. Scope Admin unlocks granting
          scopes.
        </p>
        <p>
          Create the first admin with{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig bootstrap-admin
          </code>
          . GraphQL cannot grant the first scope Admin alone.
        </p>
      </DocSection>

      <DocSection title="Background work">
        <p>
          Push queues and cron are App Engine primitives. Govig registers task
          paths under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/tasks/</code>.
          Mail uses the email queue. Other work uses default. Cron schedules
          call task URLs on a timer. See{" "}
          <DocLink href="/hosting">Hosting</DocLink> for queue and cron detail.
        </p>
      </DocSection>

      <DocSection title="Config and secrets">
        <p>
          Runtime settings live in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            config/*.env
          </code>
          . Secrets live under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/*/</code>.{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">govig dev</code>{" "}
          injects development config.{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig deploy
          </code>{" "}
          injects production config and uploads{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>.
        </p>
      </DocSection>

      <DocSection title="Related">
        <p>
          <DocLink href="/building">Building</DocLink>
          {" · "}
          <DocLink href="/hosting">Hosting</DocLink>
          {" · "}
          <DocLink href="/account">Account</DocLink>
        </p>
      </DocSection>
    </DocPage>
  )
}
