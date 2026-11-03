import { DocLink, DocPage, DocSection } from "./doc"

export function BuildingPage() {
  return (
    <DocPage
      title="Building"
      lead="What a domain can register in the shell and API. Domains extend the product without forking the chrome."
    >
      <DocSection title="Domain folder">
        <p>
          Add{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            feature/&lt;name&gt;/
          </code>{" "}
          with a short directory name. Export{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">mount.tsx</code>{" "}
          with{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">page</code> or{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">pages</code>.
          Optional dialog overlays,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">header.tsx</code>
          , and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            admin-page.tsx
          </code>{" "}
          join the same folder. Do not edit{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">main.go</code>,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            graphql/schema.graphql
          </code>
          ,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            src/App.tsx
          </code>
          , or the product shell to register the domain.
        </p>
      </DocSection>

      <DocSection title="Pages">
        <p>
          Each page entry carries path, label, order, and the React component.
          Optional{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">signedIn</code>{" "}
          sends anonymous viewers to{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/sign-in</code>.
          Optional{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">section</code>{" "}
          groups sidebar entries under a non-link label. A child path nests
          under a registered parent path when both exist.
        </p>
      </DocSection>

      <DocSection title="Client navigation">
        <p>
          Same-origin{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            &lt;a href=&quot;/path&quot;&gt;
          </code>{" "}
          links update the shell without a full document reload. The product
          shell intercepts same-origin left-clicks and changes the path with
          history.pushState. The sidebar, docs, and overlays stay mounted.
          Ctrl-click, Cmd-click, and links with target=_blank keep the browser
          default.
        </p>
        <p>
          Programmatic moves use{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            navigate
          </code>{" "}
          from{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            @/lib/navigate
          </code>
          . Components that must re-render on path change call{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            usePathname()
          </code>
          . Do not add React Router for product screens. Do not use{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            window.location.assign
          </code>{" "}
          for in-app paths.
        </p>
      </DocSection>

      <DocSection title="Header">
        <p>
          Export{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">Header</code>,{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">place</code>{" "}
          (middle or right), and{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">order</code>. The
          Govig link stays on the left. In the middle, a lower order sits
          further left. On the right, a lower order sits further right.
        </p>
      </DocSection>

      <DocSection title="Admin page">
        <p>
          An admin screen exports path, label, order, Page, scopeModel, and
          scopeMin. The sidebar shows an Admin section at the top with every
          page the signed-in caller may open. Opening the URL still requires
          sign-in. See <DocLink href="/concepts">Concepts</DocLink> for
          authorization levels.
        </p>
      </DocSection>

      <DocSection title="GraphQL slice">
        <p>
          A domain that joins the API adds{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            schema.graphql
          </code>{" "}
          and resolvers. Extend Query and Mutation. Do not declare those types
          again. Leave health on the platform schema. Do not put braces in
          descriptions. List queries take a limit and a cursor and return items
          and a next cursor.
        </p>
      </DocSection>

      <DocSection title="Tasks and cron">
        <p>
          Task handlers live under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            feature/&lt;name&gt;/task/
          </code>
          . The domain Mount registers each{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">/tasks/</code>{" "}
          path with middleware. Mail uses queue email. Other work uses default.
          Delete a task from the same queue that received it.
        </p>
        <p>
          New schedules edit{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">cron.yaml</code>{" "}
          so a GET hits a mounted task path. Deploy uploads that file with the
          app. See <DocLink href="/hosting">Hosting</DocLink>.
        </p>
      </DocSection>

      <DocSection title="UI stack">
        <p>
          The shell is React with Tailwind CSS and in-repo UI primitives.
          Product chrome lives under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            src/components/shell
          </code>
          . Domain screens live under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            feature/&lt;name&gt;/
          </code>
          . Prefer existing UI components before you add new primitives.
        </p>
        <p>
          Impeccable is the default UI design skill for the Vite app (
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            .cursor/skills/impeccable
          </code>
          ). Use it for design, redesign, polish, and critique on the shell,
          Home docs, Account overlays, and admin pages. Product truth lives in
          PRODUCT.md. Visual decisions live in DESIGN.md after a world ships.
          Ponytail still governs change size and scope. Public docs prose still
          uses the asd-ste100 skill.
        </p>
        <p>
          Color, type, and radius tokens live in{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            src/index.css
          </code>
          .
        </p>
      </DocSection>

      <DocSection title="Related">
        <p>
          <DocLink href="/concepts">Concepts</DocLink>
          {" · "}
          <DocLink href="/reference">Reference</DocLink>
          {" · "}
          <DocLink href="/get-started">Get started</DocLink>
        </p>
      </DocSection>
    </DocPage>
  )
}
