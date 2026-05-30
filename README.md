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
python3 ../google-cloud-sdk/bin/dev_appserver.py practice-api/app.yaml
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

## Setting up development server

Practice api is designed to use Google App Engine. To setup a development environment, you will need to install GCloud CLI with Google Go App Engine Component.

### Starting with a fresh new Ubuntu install

```bash
sudo apt install bison binutils gcc make libatomic1 -y
sudo apt install python3-legacy-cgi
# install google cloud
curl -O https://dl.google.com/dl/cloudsdk/channels/rapid/downloads/google-cloud-cli-linux-arm.tar.gz
tar -xf google-cloud-cli-linux-arm.tar.gz
./google-cloud-sdk/install.sh
gcloud components install app-engine-go
```

### Next install Node using Node Version Manager (NVM)
```bash
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.4/install.sh | bash
nvm install 25.9
nvm use 25.9
```

### Also need to install GoLang using GoLang Version Manager (GVM)
```bash
curl -o- https://raw.githubusercontent.com/moovweb/gvm/master/binscripts/gvm-installer | bash
gvm install go1.26.2 -B
gvm use go1.26.2
```

### Now pull in the 3 projects
- practice-api (backend server)
- practice-admin (administration portal built on ng)
- practice-app (frontend application built on react native)

```bash 
mkdir practice
cd practice

# install practice-api
git clone https://github.com/CrescendoStudios/practice-api.git
# create a secret key pair used for authentication
cd practice-api
mkdir env
cd env
openssl genrsa -out private.key 2048
openssl rsa -in private.key -pubout -out public.key
cd ../..

# install practice-admin
git clone https://github.com/CrescendoStudios/practice-admin.git
cd practice-admin
npm install -g @angular/cli
npm install
npm run build
cd ..

# install practice-app
git clone https://github.com/CrescendoStudios/practice-app.git
cd practice-app
npm install
npm run export:web
cd..

# run development server
python3 ../google-cloud-sdk/bin/dev_appserver.py ./practice-api/app.yaml 

---

For more on App Engine Go runtimes and Datastore, see the [App Engine Go documentation](https://cloud.google.com/appengine/docs/standard/go) and [Datastore](https://cloud.google.com/datastore/docs) guides.
