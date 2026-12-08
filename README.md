# Govig

Govig is a full-stack framework designed to run with Google App Engine. The **Go** service exposes a **GraphQL** API and stores data in **Cloud Datastore**. The **Vite** app serves Govig admin. The **Expo** product app in `apps/mobile` renders published framework docs from the CMS. Both frontends use the same GraphQL schema. Vite domain screens live in `feature/<name>/` with their Go code. The Vite shell and client live in `src/`.

Agents building Govig follow [Ponytail](https://github.com/DietrichGebert/ponytail) by default: the smallest change that fully does the job. The ruleset is [`AGENTS.md`](AGENTS.md). Cursor also loads `.cursor/rules/ponytail.mdc` and the `ponytail` skill. Vite UI design defaults to the [`impeccable`](.cursor/skills/impeccable) skill (see [`PRODUCT.md`](PRODUCT.md), [`DESIGN.md`](DESIGN.md), and `/building`).

## Stack

| Concern | Technology |
|--------|------------|
| Language | [Go](https://go.dev/) 1.25.14. Module path is `github.com/geoct826/govig`. App Engine runtime is `go125`; the local dev server does not support `go127` |
| API | [GraphQL](https://graphql.org/) ([graphql-go](https://github.com/graph-gophers/graphql-go) with the Relay handler) at `/graphql` |
| Frontend | [Vite](https://vite.dev/), React, Tailwind CSS, and [shadcn/ui](https://ui.shadcn.com/) at the repository root; same-origin [client navigation](docs/navigation.md) without a full reload |
| Hosting | [Google App Engine](https://cloud.google.com/appengine) (`app.yaml`, `runtime: go125`) |
| Database | [Cloud Datastore](https://cloud.google.com/datastore) (`google.golang.org/appengine/v2/datastore`) |

## GraphQL

The API is served at **`/graphql`** (POST for queries and mutations). The platform schema is `graphql/schema.graphql`. Each domain adds `feature/<name>/schema.graphql`. Go composes those files. Vite and Expo each generate a client from the shared schema and their own operations. Resolvers for a domain live under `feature/<name>/`. `health` stays in `graphql/`. Models that map to Datastore entities are under `model/`. How to add a domain is [Feature registration](docs/feature.md).

## Account flow

Register, sign-in, invite, password reset, profile, and the sessions behind them are documented in [Account flow](docs/account-flow.md). It covers the Go API, Vite password flows, and Expo email OTP. Set `EXPO_ACCOUNT` in `config/<env>.env` to `on` or `off` to show or hide Expo sign-in and protected pages. Vite sign-in does not use that setting. See [Runtime config](docs/config.md).

## Logging

API and task requests are one JSON object per line for Cloud Logging. Log Explorer indexes `severity`, `httpRequest`, `logging.googleapis.com/labels`, and the `jsonPayload` keys. The field list, the event names, and what must stay out of a line are in [Logging](docs/logging.md).

## App Engine configuration

`app.yaml` defines the service, runtime, static asset handlers, and the Go catch-all. App Engine APIs (Datastore included) are enabled there. Runtime origin, CORS, and secret paths are `docs/config.md` (`config/<env>.env` + `env/<env>/`). `govig dev` injects dev config; cloud deploys are `docs/deploy.md`.

## Local development

Install the `govig` command once, from this repo:

```bash
go install ./cmd/govig
```

`govig dev` starts the App Engine backend, the Vite admin at `http://localhost:5173/govig`, and the [Expo product app](docs/product-app.md) at `http://localhost:8081` when `apps/mobile` is present. It installs missing Expo dependencies from the lockfile and stops all services when you quit. Vite proxies `/graphql` to `http://localhost:8080/graphql`. The App Engine dev console is at `http://localhost:8000`.

The CLI regenerates `feature/wire_gen.go` when a domain `schema.graphql` appears or disappears. Vite's dev script watches the GraphQL schemas and operation documents and regenerates the TypeScript client. Config comes from `config/dev.env` and `env/dev/`. A shell `PUBLIC_BASE_URL` overrides the file. Go 1.25, Node, a Java 25+ JRE, and the Cloud SDK must be on `PATH`.

If Linux runs out of file watches, the launcher restarts once with polling for Go and Vite and Fast Refresh disabled for Expo. See [Expo product app development](docs/product-app.md#develop).

The refresh cookie is always `Secure` (see [Account flow](docs/account-flow.md)). On `http://localhost` that still works: modern browsers treat localhost as a secure context. Do not drop the `Secure` flag to “fix” local sign-in.

```bash
govig dev
```

`go test ./...` is the suite. In-memory tests always run. Tests that Put start a local App Engine API server and need `dev_appserver.py` (same as `govig dev`). `npm test` runs Vitest for shell helpers. CI runs both suites plus `npm run typecheck` and `npm run lint` on push and pull request. See `docs/testing.md`.

First admin: `govig bootstrap-admin --email=…` while `govig dev` is running (local file Datastore), or `--project=…` for production. Details: `docs/authorization.md`.

A fresh Datastore has no published CMS pages. Seed the seven docs with `govig seed-pages` (same local/cloud pattern as bootstrap). `govig seed-pages --overwrite` replaces those starter pages. Expo renders them; Vite edits them at `/govig/content`. Details: `docs/pages.md`.

Reinstall the command with `go install ./cmd/govig` after you pull CLI changes. Restart `govig dev` after you change `EXPO_ACCOUNT`. Expo reads that value when it starts.

## Build and deploy

Build the Expo web product with `govig build product stage` or `govig build product prod`. Set the matching environment’s HTTPS GraphQL endpoint and product site origin, then publish the export with Firebase Hosting. See [Expo web release](docs/deploy.md#expo-web-release).

`govig build` writes the Vite app to `dist/app` using `config/prod.env`. `govig deploy stage` and `govig deploy prod` each build with that env’s config, require `GCP_PROJECT` in the file, and deploy to that App Engine project. Bare `govig deploy` exits with usage. Details: [Deploy](docs/deploy.md). Cron jobs are `docs/cron.md`. Config layout is `docs/config.md`.

```bash
govig build
govig deploy stage
govig deploy prod
```

`app.yaml` serves `dist/app/assets`. The Go app serves `dist/app/index.html` for page routes. Git tracks the Go and Vite source. `/dist` and `node_modules` stay out of git. Deploy uploads the Go service (including only the active `env/<stage|prod>/`) and the local `dist/app` build, and leaves the Vite source and `env/dev/` out.

## Stage bot

`govig-stage-bot/` is an Agent SDK package that implements remote feature requests, runs local tests, and deploys **stage only** (`govig deploy stage`). From that directory: `npm install`, then `npx agent-sdk dev` (see its `.env.example`). It is not part of `go test` or the Vite app.

## Project layout

| Path | Role |
|------|------|
| `AGENTS.md` | Default Ponytail ruleset for every agent working in this repo |
| `govig-stage-bot/` | Agent SDK bot: remote feature → local test → stage deploy |
| `main.go` | HTTP routes, GraphQL handler, App Engine entrypoint. Mounts features; it does not name them. |
| `docs/account-flow.md` | Account API, Vite password flows, and Expo OTP |
| `docs/product-app.md` | Expo development, account routes, and builds |
| `docs/public-docs.md` | Public CMS copy lives in Expo, not Vite |
| `docs/pages.md` | Pages CMS (`SitePage` / `SiteBlock`), seed, Content admin, Expo render |
| `docs/feature.md` | How a domain registers a schema slice, resolvers, tasks, and a page |
| `docs/navigation.md` | Client navigation and overlay return |
| `docs/config.md` | Env config files and secret layout |
| `docs/deploy.md` | `govig deploy stage|prod` |
| `docs/storage.md` | GCS object put/delete helper |
| `config/` | Committed `dev.env` / `stage.env` / `prod.env` (origin, CORS, paths) |
| `docs/task-queue.md` | App Engine task queue |
| `docs/jobs.md` | Job history and manual retry |
| `docs/cron.md` | Scheduled task paths |
| `docs/forget-password-task.md` | Forget-password task |
| `docs/register-task.md` | Register mail task |
| `docs/resend-task.md` | Resend mail task |
| `docs/otp-task.md` | OTP mail task |
| `docs/invite-task.md` | Invite mail task |
| `docs/email-change-task.md` | Email change and the old-address notice |
| `docs/logging.md` | Request logs for Cloud Logging / Log Explorer |
| `docs/testing.md` | In-memory tests vs Datastore (`dstest`) |
| `feature/` | Domains. A folder can be a Vite page, and it adds a schema slice, resolvers, `task/` handlers, and a `store/` when it joins the API. `wire_gen.go` is generated. CMS content is `feature/pages/` (Expo renders; Vite Content admin edits). |
| `graphql/` | Platform GraphQL schema and the health resolver |
| `model/` | Shared Datastore kinds: Person, User, Session, Scope, Device, Job, SitePage, SiteBlock, EmailAddress, and rate counters |
| `service/` | Middleware, JWT, logging, object storage |
| `helper/` | Shared helpers |
| `app.yaml` | App Engine service and routing |
| `src/` | Vite shell and GraphQL client |
| `package.json` | Vite app: dev, build, and the generated client |
| `cmd/govig/` | `govig` command: dev, build, deploy, seed-pages, bootstrap-admin |

## Setting up the development environment

These steps match a working Ubuntu arm64 setup. On x86_64, use `google-cloud-cli-linux-x86_64.tar.gz` and `go1.25.14.linux-amd64.tar.gz` instead of the arm64 archives below. Stay on Go 1.25. The local development server accepts runtime `go125` and rejects `go127`.

### System packages

`dev_appserver.py` still imports Python's `cgi` module, which Python 3.13+ no longer ships. `python3-legacy-cgi` puts it back.

```bash
sudo apt install bison binutils gcc make libatomic1 python3-legacy-cgi -y
```

### Google Cloud CLI

Install the latest CLI into `$HOME/google-cloud-sdk`, then add the App Engine and Datastore components. `beta` is required for `gcloud beta emulators datastore`.

```bash
cd "$HOME"
curl -O https://dl.google.com/dl/cloudsdk/channels/rapid/downloads/google-cloud-cli-linux-arm.tar.gz
tar -xf google-cloud-cli-linux-arm.tar.gz
./google-cloud-sdk/install.sh --quiet --path-update true --command-completion true
./google-cloud-sdk/bin/gcloud components install app-engine-go app-engine-python cloud-datastore-emulator beta --quiet
```

Open a new shell so `gcloud` is on `PATH`. `install.sh` adds that to `~/.bashrc`.

### Java 25

The Datastore emulator on current Cloud SDK releases needs a Java 25+ JRE. Java 21 is not enough.

```bash
curl -fL -o /tmp/OpenJDK25U-jre_aarch64_linux_hotspot_25.0.5_8.tar.gz \
  https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5%2B8/OpenJDK25U-jre_aarch64_linux_hotspot_25.0.5_8.tar.gz
mkdir -p "$HOME/sdk"
tar -C "$HOME/sdk" -xzf /tmp/OpenJDK25U-jre_aarch64_linux_hotspot_25.0.5_8.tar.gz
```

That extracts to `$HOME/sdk/jdk-25.0.5+8-jre`.

### Go 1.25.14

```bash
curl -fL -o /tmp/go1.25.14.linux-arm64.tar.gz https://go.dev/dl/go1.25.14.linux-arm64.tar.gz
mkdir -p "$HOME/sdk"
rm -rf "$HOME/sdk/go"
tar -C "$HOME/sdk" -xzf /tmp/go1.25.14.linux-arm64.tar.gz
```

### Shell profile

Add this to `~/.bashrc`, then open a new shell:

```bash
export JAVA_HOME="$HOME/sdk/jdk-25.0.5+8-jre"
export PATH="$HOME/sdk/go/bin:$JAVA_HOME/bin:$PATH"
```

Check the toolchain before starting the server:

```bash
go version          # go1.25.14 linux/arm64
java -version       # openjdk 25
gcloud --version    # includes app-engine-go and cloud-datastore-emulator
```

### JWT keys and modules

From this repo, create the signing keys under `env/dev/` and `env/prod/` (`env/` is gitignored) and download modules:

```bash
mkdir -p env/dev env/prod
openssl genrsa -out env/dev/private.key 2048
openssl rsa -in env/dev/private.key -pubout -out env/dev/public.key
chmod 600 env/dev/private.key
cp env/dev/private.key env/dev/public.key env/prod/
go mod download
```

### Node and the frontends

The single-page app is the Vite project at the repo root (`package.json`, `src/`).

```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.8/install.sh | bash
export NVM_DIR="$HOME/.nvm"
. "$NVM_DIR/nvm.sh"
nvm install 26
nvm use 26
npm install
```

---

For more on App Engine Go runtimes and Datastore, see the [App Engine Go documentation](https://cloud.google.com/appengine/docs/standard/go) and [Datastore](https://cloud.google.com/datastore/docs) guides.
