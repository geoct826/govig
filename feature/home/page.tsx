import { DocLink, DocSection } from "./doc"

const zones = [
  {
    href: "/building",
    label: "Shell",
    plate: "01",
    body: "One product chrome for docs, product, and admin.",
  },
  {
    href: "/concepts",
    label: "Features",
    plate: "02",
    body: "Domain folders register pages without forking the shell.",
  },
  {
    href: "/hosting",
    label: "Hosting",
    plate: "03",
    body: "App Engine, Datastore, queues, and deploy.",
  },
  {
    href: "/account",
    label: "Account",
    plate: "04",
    body: "People, sessions, overlays, and admin.",
  },
]

export function HomePage() {
  return (
    <div className="flex flex-col gap-10">
      <header className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex max-w-xl flex-col gap-3">
          <h1 className="font-heading text-4xl font-semibold tracking-tight sm:text-5xl">
            Govig
          </h1>
          <p className="text-lg leading-7 text-plan">
            A modern platform for agentic development of full-function SPAs —
            clean and extensible.
          </p>
        </div>
        <p className="font-mono text-[11px] leading-4 whitespace-pre-line text-plan sm:text-right">
          {"plate · home\none project · one shell\napp engine · go125"}
        </p>
      </header>

      <section
        aria-label="Project plan"
        className="relative overflow-hidden rounded-tr-[5rem] border border-plan/50 bg-card/60 p-5 sm:p-8"
      >
        <div
          aria-hidden
          className="pointer-events-none absolute -top-24 -right-24 size-[28rem] rounded-full border-2 border-foreground/20"
        />
        <div className="relative grid gap-4 sm:grid-cols-2">
          {zones.map((zone, index) => (
            <a
              key={zone.href}
              href={zone.href}
              className="plan-signal group flex flex-col gap-2 border border-dashed border-plan/55 bg-background/90 p-4 transition-colors hover:border-plan hover:bg-plan/5"
              style={{ animationDelay: `${index * 80}ms` }}
            >
              <span className="font-mono text-[10px] tracking-[0.14em] text-plan uppercase">
                {zone.plate} {zone.label}
              </span>
              <span className="font-heading text-xl font-semibold tracking-tight group-hover:text-plan">
                {zone.label}
              </span>
              <span className="text-sm leading-6 text-muted-foreground">
                {zone.body}
              </span>
            </a>
          ))}
        </div>
        <div className="relative mt-8 flex justify-end">
          <a
            href="/get-started"
            className="inline-flex -rotate-2 items-center bg-callout px-6 py-3 text-base font-semibold text-callout-foreground shadow-[0_4px_16px_-4px_color-mix(in_oklch,var(--foreground)_40%,transparent)] transition-[transform,filter] hover:rotate-0 hover:brightness-105"
          >
            Get started
          </a>
        </div>
      </section>

      <div className="mx-auto flex w-full max-w-3xl flex-col gap-10">
        <DocSection title="Why App Engine">
          <p>
            Govig assumes App Engine Standard with the Go runtime{" "}
            <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
              go125
            </code>
            .
          </p>
          <p>
            It uses App Engine APIs for Datastore, Memcache, push task queues,
            and cron. Local development uses the App Engine development server,
            not a plain Go process.
          </p>
          <p>
            The server exposes a GraphQL API and stores data in Cloud Datastore.
          </p>
        </DocSection>

        <DocSection title="Stack">
          <ul className="list-disc space-y-1 pl-5 marker:text-plan">
            <li>Go 1.25 on App Engine runtime go125</li>
            <li>GraphQL at /graphql</li>
            <li>
              Vite, React, Tailwind CSS, and the Impeccable UI design skill for
              agents
            </li>
            <li>Cloud Datastore and Memcache</li>
            <li>Push queues named default and email</li>
          </ul>
        </DocSection>

        <DocSection title="What this site includes">
          <p>This site is the public documentation. Home owns these pages.</p>
          <p>Account documents the Account feature.</p>
          <p>
            The govig command starts local development, builds the app, deploys
            to App Engine, and creates the first admin.
          </p>
        </DocSection>

        <DocSection title="Project shape">
          <ul className="list-disc space-y-1 pl-5 marker:text-plan">
            <li>
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                feature/&lt;name&gt;/
              </code>{" "}
              — one domain folder per product area
            </li>
            <li>
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                src/
              </code>{" "}
              — shell and client
            </li>
            <li>
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                model/
              </code>{" "}
              and{" "}
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                service/
              </code>{" "}
              — shared kinds and platform helpers
            </li>
            <li>
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                config/
              </code>{" "}
              and{" "}
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                env/
              </code>{" "}
              — runtime settings and secrets
            </li>
            <li>
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                app.yaml
              </code>
              ,{" "}
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                queue.yaml
              </code>
              ,{" "}
              <code className="rounded-sm border border-plan/30 bg-muted px-1 py-0.5 font-mono text-xs">
                cron.yaml
              </code>{" "}
              — App Engine deploy files
            </li>
          </ul>
        </DocSection>

        <DocSection title="Next">
          <ul className="space-y-3">
            <li className="flex flex-col gap-1">
              <DocLink href="/get-started">Get started</DocLink>
              <span className="text-muted-foreground">
                Install the tools. Run the app locally. Create the first admin.
              </span>
            </li>
            <li className="flex flex-col gap-1">
              <DocLink href="/hosting">Hosting</DocLink>
              <span className="text-muted-foreground">
                See how Govig runs on Google App Engine.
              </span>
            </li>
            <li className="flex flex-col gap-1">
              <DocLink href="/building">Building</DocLink>
              <span className="text-muted-foreground">
                What a domain registers, plus React, Tailwind, and Impeccable.
              </span>
            </li>
          </ul>
        </DocSection>
      </div>
    </div>
  )
}
