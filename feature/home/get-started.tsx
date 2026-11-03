import { DocLink, DocPage, DocSection, DocSteps } from "./doc"

export function GetStartedPage() {
  return (
    <DocPage
      title="Get started"
      lead="Install the toolchain. Run Govig locally. Create the first admin."
    >
      <DocSection title="Prerequisites">
        <ul className="list-disc space-y-1 pl-5">
          <li>Go 1.25 (the local App Engine server rejects go127)</li>
          <li>Node for the Vite app</li>
          <li>Java 25 or newer for the Datastore emulator</li>
          <li>
            Google Cloud SDK with app-engine-go, app-engine-python,
            cloud-datastore-emulator, and beta
          </li>
          <li>
            On Ubuntu with Python 3.13+, install{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              python3-legacy-cgi
            </code>{" "}
            so{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">
              dev_appserver.py
            </code>{" "}
            can import cgi
          </li>
        </ul>
        <p>
          Full package install steps live in the repository README. Create a
          Google Cloud project and enable App Engine before you deploy. See{" "}
          <DocLink href="/hosting">Hosting</DocLink>.
        </p>
      </DocSection>

      <DocSection title="Install the CLI">
        <DocSteps
          steps={[
            <>
              Open a shell in the Govig repository.
            </>,
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                go install ./cmd/govig
              </code>
              .
            </>,
            <>
              Confirm{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">govig</code>{" "}
              is on your PATH.
            </>,
          ]}
        />
      </DocSection>

      <DocSection title="Create JWT keys">
        <DocSteps
          steps={[
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                mkdir -p env/dev env/prod
              </code>
              .
            </>,
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                openssl genrsa -out env/dev/private.key 2048
              </code>
              .
            </>,
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                openssl rsa -in env/dev/private.key -pubout -out
                env/dev/public.key
              </code>
              .
            </>,
            <>
              Restrict the private key:{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                chmod 600 env/dev/private.key
              </code>
              .
            </>,
            <>
              Copy both keys into{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                env/prod/
              </code>{" "}
              for local deploy tests. Use different production keys before a
              real deploy.
            </>,
          ]}
        />
      </DocSection>

      <DocSection title="Run locally">
        <DocSteps
          steps={[
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                govig dev
              </code>
              .
            </>,
            <>
              Open the app at{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                http://localhost:5173
              </code>
              . The Vite server proxies GraphQL to the API.
            </>,
            <>
              Use API{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                http://localhost:8080
              </code>{" "}
              and the App Engine admin console at{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                http://localhost:8000
              </code>
              .
            </>,
          ]}
        />
        <p>
          The Go side is the App Engine local runtime. Details:{" "}
          <DocLink href="/hosting">Hosting</DocLink>.
        </p>
      </DocSection>

      <DocSection title="Create the first admin">
        <DocSteps
          steps={[
            <>Keep govig dev running.</>,
            <>
              Run{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                govig bootstrap-admin --email=you@example.com
              </code>
              .
            </>,
            <>
              Store the printed password. The command shows it once.
            </>,
          ]}
        />
        <p>
          For production Datastore, add{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            --project=YOUR_PROJECT_ID
          </code>{" "}
          and use Application Default Credentials. Accounts admin needs this
          first admin. See <DocLink href="/account">Account</DocLink>.
        </p>
      </DocSection>

      <DocSection title="First deploy">
        <p>
          Run{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig deploy
          </code>{" "}
          when JWT keys exist under{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">env/prod/</code>.
          Deploy details: <DocLink href="/hosting">Hosting</DocLink>.
        </p>
      </DocSection>

      <DocSection title="Next">
        <p>
          Read what a domain can register:{" "}
          <DocLink href="/building">Building</DocLink>. Or read{" "}
          <DocLink href="/concepts">Concepts</DocLink>.
        </p>
      </DocSection>
    </DocPage>
  )
}
