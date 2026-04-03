# Backend

This service is written in **Go** and deployed on **Google App Engine**. It uses **Google Cloud Datastore** (via the App Engine Datastore API) for persistence and exposes a **GraphQL** API for clients.

## Stack

| Concern | Technology |
|--------|------------|
| Language | [Go](https://go.dev/) (see `go.mod` for the toolchain version) |
| Hosting | [Google App Engine](https://cloud.google.com/appengine) (`app.yaml`, `runtime: go125`) |
| Database | [Cloud Datastore](https://cloud.google.com/datastore) (`google.golang.org/appengine/v2/datastore`) |
| GraphQL | [graphql-go](https://github.com/graph-gophers/graphql-go) with the Relay handler |

## GraphQL

The API is served at **`/graphql`** (POST for queries and mutations). The schema and resolvers live under `graphql/`; models that map to Datastore entities are under `model/`.

For development and debugging, **`/graphiql`** serves a GraphiQL page when the corresponding static asset is present in the build output.

## App Engine configuration

- **`app.yaml`** defines the service, runtime, static handlers for bundled front-end assets, and the catch-all handler that runs the Go app (`script: _go_app`).
- **`GAE_APP_ENGINE_APIS: 'true'`** and **`app_engine_apis: true`** enable App Engine APIs (including Datastore) for the runtime.
- JWT signing keys are configured via **`JWT_PRIVATE_KEY_PATH`** and **`JWT_PUBLIC_KEY_PATH`** (see `env/` and `service` package).

## Local development

Run the App Engine development server from this directory (or your project root, depending on how `app.yaml` is laid out), for example:

```bash
python3 ../google-cloud-sdk/bin/dev_appserver.py app.yaml
```

Ensure Go dependencies are resolved:

```bash
go mod download
```

## Build and deploy

Build the Go app and deploy with the [Google Cloud SDK](https://cloud.google.com/sdk):

```bash
gcloud app deploy
```

Deploy only after static assets under `dist/` (e.g. admin app, public files) are built as you expect for production; `app.yaml` references those paths.

## Project layout

| Path | Role |
|------|------|
| `main.go` | HTTP routes, GraphQL handler, App Engine entrypoint |
| `graphql/` | GraphQL schema, resolvers, mutations |
| `model/` | Datastore-backed entities and data access |
| `service/` | Middleware, JWT, logging |
| `helper/` | Shared helpers |
| `app.yaml` | App Engine service and routing |

---

For more on App Engine Go runtimes and Datastore, see the [App Engine Go documentation](https://cloud.google.com/appengine/docs/standard/go) and [Datastore](https://cloud.google.com/datastore/docs) guides.
