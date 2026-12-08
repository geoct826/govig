package pages

import (
	"encoding/json"

	"github.com/geoct826/govig/model"
)

// SeedPage is one page fixture for seed-pages (local handler and cloud CLI).
type SeedPage struct {
	Page   model.SitePage
	Blocks []model.SiteBlock
}

// SeedPageFixtures returns the seven docs. Exported for the cloud seed CLI.
func SeedPageFixtures() []SeedPage {
	return seedPages()
}

func mustProps(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func seedPages() []SeedPage {
	return []SeedPage{
		{
			Page: model.SitePage{
				Id: "home", Slug: "home", Title: "Govig",
				Lead:      "A framework for building a product app and its admin tools with one Go API.",
				SortOrder: 0, Published: true, Nav: true,
			},
			Blocks: []model.SiteBlock{
				{
					Kind: model.BlockHero, SortOrder: 0, Published: true,
					PropsJSON: mustProps(model.HeroBlockProps{
						Headline: "Govig",
						Tagline:  "A framework for building a product app and its admin tools with one Go API.",
						Primary:  &model.HeroLinkProps{Label: "Get started", Href: "/get-started"},
					}),
				},
				{
					Kind: model.BlockList, SortOrder: 10, Published: true,
					PropsJSON: mustProps(model.ListBlockProps{
						Title: "Architecture",
						Items: []string{
							"Go serves the GraphQL API on App Engine.",
							"Expo renders the product and this guide on web and native.",
							"Vite gives operators tools for accounts, content, devices, and jobs.",
						},
					}),
				},
				{
					Kind: model.BlockMarkdown, SortOrder: 20, Published: true,
					PropsJSON: mustProps(model.MarkdownBlockProps{Body: homeMarkdown}),
				},
				{
					Kind: model.BlockCTA, SortOrder: 30, Published: true,
					PropsJSON: mustProps(model.CTABlockProps{
						Title: "Ready to run locally?",
						Label: "Get started",
						Href:  "/get-started",
					}),
				},
			},
		},
		{
			Page: model.SitePage{
				Id: "get-started", Slug: "get-started", Title: "Get started",
				Lead:      "Run the development stack, create the first admin, and publish the starter guide.",
				SortOrder: 10, Published: true, Nav: true,
			},
			Blocks: []model.SiteBlock{
				{
					Kind: model.BlockSteps, SortOrder: 0, Published: true,
					PropsJSON: mustProps(model.StepsBlockProps{
						Title: "Install the toolchain",
						Steps: []string{
							"Install Go 1.25, Node 26, Java 25, OpenSSL, and the Google Cloud SDK.",
							"From the repository root, install the govig command and the Vite packages.",
							"Create local signing keys when this checkout does not have them.",
							"Run govig dev to start the API, the admin, and the product app.",
							"Create the first admin, then seed this guide.",
						},
					}),
				},
				{
					Kind: model.BlockMarkdown, SortOrder: 10, Published: true,
					PropsJSON: mustProps(model.MarkdownBlockProps{Body: getStartedMarkdown}),
				},
			},
		},
		{
			Page: model.SitePage{
				Id: "hosting", Slug: "hosting", Title: "Hosting",
				Lead:      "Deploy the Go API and Vite admin to App Engine, then publish Expo web to Firebase Hosting.",
				SortOrder: 20, Published: true, Nav: true,
			},
			Blocks: []model.SiteBlock{
				{
					Kind: model.BlockSteps, SortOrder: 0, Published: true,
					PropsJSON: mustProps(model.StepsBlockProps{
						Title: "Publish an environment",
						Steps: []string{
							"Set the public URL, the Expo site URL, the API URL, and CORS_ORIGINS.",
							"Put JWT keys and service secrets in the matching env directory.",
							"Deploy the API and the Vite admin to App Engine.",
							"Create the admin and seed the guide in that Google Cloud project.",
							"Build the Expo website and publish it to Firebase Hosting.",
						},
					}),
				},
				{
					Kind: model.BlockMarkdown, SortOrder: 10, Published: true,
					PropsJSON: mustProps(model.MarkdownBlockProps{Body: hostingMarkdown}),
				},
			},
		},
		docPage("concepts", "Concepts", 40,
			"Domains, GraphQL, data, sessions, authorization, and background work.",
			conceptsMarkdown),
		docPage("building", "Building", 50,
			"Add a domain, connect both clients, and publish CMS content.",
			buildingMarkdown),
		docPage("reference", "Reference", 70,
			"Find CLI commands, repository paths, and configuration.",
			referenceMarkdown),
		docPage("operate", "Operate", 80,
			"Logging, cache, analytics, tests, and troubleshooting.",
			operateMarkdown),
	}
}

func docPage(slug, title string, order int32, lead, body string) SeedPage {
	return SeedPage{
		Page: model.SitePage{
			Id: slug, Slug: slug, Title: title, Lead: lead,
			SortOrder: order, Published: true, Nav: true,
		},
		Blocks: []model.SiteBlock{{
			Kind: model.BlockMarkdown, Published: true,
			PropsJSON: mustProps(model.MarkdownBlockProps{Body: body}),
		}},
	}
}

const homeMarkdown = `## What you can build

Use Expo for customer screens and published pages. Set EXPO_ACCOUNT to on to show email-code sign-in and protected pages. Set it to off to hide them. Vite sign-in stays on. Use Vite for operator tools. Both apps use the same GraphQL schema and the same account records.

App Engine runs the API and the Vite admin. Firebase Hosting runs the Expo website. Datastore stores records. Memcache stores short-lived access grants and permission lists. Queues send mail. A daily job removes expired sessions.

## Read the guide

- [Get started](/get-started) runs Govig on your computer.
- [Hosting](/hosting) publishes the API, the admin, and the Expo website.
- [Concepts](/concepts) explains accounts, permissions, and stored data.
- [Building](/building) shows where to add a feature and how to publish a page.
- [Reference](/reference) lists commands, folders, and settings.
- [Operate](/operate) covers jobs, logs, and tests.
`

const getStartedMarkdown = `## Install the packages

Install the App Engine Go and Python components with the Cloud SDK. Install the legacy CGI module when Python does not include cgi. Put the Go binary directory on PATH.

~~~sh
go install ./cmd/govig
npm ci
~~~

govig dev installs the Expo packages when they are missing.

## Create local signing keys

Run these commands for a new checkout. Keep the existing keys when this environment already has them.

~~~sh
mkdir -p env/dev
openssl genrsa -out env/dev/private.key 2048
openssl rsa -in env/dev/private.key -pubout -out env/dev/public.key
chmod 600 env/dev/private.key
~~~

## Local addresses

Run govig dev from the repository root.

| Local URL | What it serves |
| --- | --- |
| http://localhost:8080/graphql | Go GraphQL API |
| http://localhost:5173/govig | Vite admin |
| http://localhost:8081 | Expo product and this guide |
| http://localhost:8000 | App Engine development console |

Set EXPO_ACCOUNT in config/dev.env. Use on to show Expo sign-in and protected pages. Use off to hide them. Vite sign-in stays on. Run go install ./cmd/govig again after you pull CLI changes. Restart govig dev after you change EXPO_ACCOUNT.

## Create the first admin

Open a second terminal while govig dev is running. Replace the sample email with your address.

~~~sh
govig bootstrap-admin --email=you@example.com
govig seed-pages
~~~

The command prints a password once. Sign in to Vite with that email and password. The new admin can open Accounts, Devices, and Jobs. Content stays closed until you grant page Write in Accounts.

Seed adds a page only when that slug is missing. It leaves an existing page as it is. Run govig seed-pages --overwrite to replace the starter pages and their blocks. Add a Bird API key and a sender address before you test email codes.

For a public release, see [Hosting](/hosting).
`

const hostingMarkdown = `## What each host serves

App Engine Standard runs Go 1.25. It serves the API and the Vite admin from dist/app. Firebase Hosting serves the Expo website from dist/product/stage or dist/product/prod.

## Set browser access before you deploy

CORS_ORIGINS lists the websites that may call the API from a browser. An empty value allows every website. config/stage.env leaves CORS_ORIGINS empty. config/prod.env lists https://govig.com.

Set CORS_ORIGINS to the exact Firebase Hosting origin for that environment. When production also uses https://govig.com, keep that origin in the list. The Vite admin shares the API host, so it does not need an entry.

Change CORS_ORIGINS, then deploy the API. After that deploy, build and publish the Expo website. A browser on the product site can read the API only after the deployed API allows that origin.

## Deploy the API and admin

Create the App Engine app and sign in to the Google Cloud CLI. Set GCP_PROJECT and PUBLIC_BASE_URL in config/stage.env or config/prod.env. Put JWT keys and service secrets under env/stage or env/prod.

govig deploy builds Vite and deploys the Datastore indexes. It waits until those indexes are ready. Then it deploys the app, the queues, and the daily job. It uploads the secret directory for that environment.

~~~sh
govig deploy stage
govig bootstrap-admin --email=you@example.com --project=YOUR_GCP_PROJECT
govig seed-pages --project=YOUR_GCP_PROJECT
~~~

Use prod instead of stage for production. Clear DATASTORE_EMULATOR_HOST before these cloud commands. When that variable is set, the writes go to the local emulator.

## Publish the Expo website

Set EXPO_PUBLIC_API_URL to the hosted URL that ends in /graphql. Set EXPO_PUBLIC_SITE_URL to the product site origin. Bind the Firebase Hosting target, then build and deploy. Run the commands from the repository root.

~~~sh
firebase target:apply hosting stage YOUR_SITE_ID --project YOUR_FIREBASE_PROJECT
govig build product stage
firebase deploy --only hosting:stage --project YOUR_FIREBASE_PROJECT
~~~

Use prod in place of stage for production. Firebase serves each public page at a clean URL. A missing page returns 404.

Open a published page on the Hosting origin and reload it. When EXPO_ACCOUNT is on, sign in with an email code against that API. When it is off, the product site has no sign-in screen. The build stores the API URL in the public bundle. For production, submit /sitemap.xml in Search Console.
`

const conceptsMarkdown = `## Domains and data

A domain is one feature folder under feature/. It can hold API fields, background tasks, and Vite screens. Go joins those schema slices into one GraphQL API. Each app generates its client from that schema and from its own operations.

Shared Datastore records live in model/. Account keeps password hashes, verification records, and mail rules in its own store. The person id stays the same when the email address changes.

## Accounts and sessions

Set EXPO_ACCOUNT to on before you use the steps below. Set it to off to hide Expo sign-in. Vite sign-in stays on.

Expo uses a six-digit email code to sign in and to register. A new person enters a name after the code is accepted. The profile lists sessions. The user can sign out of one session. Expo creates a device id when the user requests a code.

Vite uses an email address and a password. It can register, confirm an address, invite a person, reset a password, and change an email address. An account that has no password cannot sign in to Vite until a password is set.

Both apps keep the access token in memory. Vite also stores a refresh token in session storage and sends it on refresh and sign-out. An HTTP-only cookie keeps a second copy of that refresh token. Expo stores the refresh token in SecureStore on a phone and in local storage on the web. Expo does not send the admin cookie. Sign-out removes the access grant for that session.

## Permissions

A scope is permission to use one admin area. The levels are Read, Write, and Admin. The API marks each root field as public, optional, or signed-in. Each resolver then checks the scope and the owner.

| Vite tool | Scope required to open |
| --- | --- |
| Accounts at /govig/accounts | person Read |
| Content at /govig/content | page Write |
| Devices at /govig/device | device Admin |
| Jobs at /govig/jobs | job Read |

The bootstrap command grants Admin for person, scope, device, and job. It does not grant page. Grant page access from Accounts. job Read opens the job list. job Admin can retry a failed cleanup job.
`

const buildingMarkdown = `## Add an API domain

1. Create a folder under feature/. Add schema.graphql, a Resolver, the scope model list, and a Mount function.
2. Extend Query or Mutation in the domain schema. Classify each new root field in feature/root_auth.go.
3. Check scope and ownership in the resolver. Use the existing helpers and return stable GraphQL error codes.
4. Generate the Go wiring and both clients from the repository root. Regenerate the affected client when its operations change.

~~~sh
go generate ./feature
npm run codegen
npm run codegen --prefix apps/mobile
~~~

Collection queries use a limit and cursor. Return items and the next cursor. Order results by a stable field and then by key.

## Add screens

Use Expo Router in apps/mobile/app for customer screens. Put protected screens under apps/mobile/app/(signed-in)/app/. The layout restores the session and returns the user to the requested screen after sign-in. Those screens stay hidden when EXPO_ACCOUNT is off.

Use mount.tsx for Vite pages and overlays. Use admin-page.tsx or a file ending in -admin-page.tsx for an admin tool. Give it a path, label, order, and minimum scope. The hub at /govig shows the tools available to the operator. Export a header.tsx file to add a domain item to the Vite header.

## Publish content

Open **Content** in Vite. Create a page with a title and slug. Add Markdown or structured blocks. Publish both the page and its blocks. Select **Show in nav** to add the page to the Expo navigation.

Expo shows the published home page at /. It shows each other one-part slug at the matching path. This starter guide is the seed in feature/pages/seed_data.go. A later seed leaves an existing page as it is. Run govig seed-pages --overwrite to replace the starter pages. Edit a live site in Content. Rebuild and deploy the Expo website after you publish, edit, or unpublish a page.

A Markdown block can show headings, lists, links, fenced code, and tables. Raw HTML is omitted. An image shows its alt text. A link that only names a section on the same page does not open.

## Add background work

Mount a handler under /tasks/. Use the email queue for mail and the default queue for other work. Check queue or cron trust in the handler. Register tracked work with service.MountJob. Keep task payloads small and handle repeat delivery safely.
`

const referenceMarkdown = `## CLI commands

| Command | Purpose |
| --- | --- |
| govig dev | Start Go, Vite, and Expo locally |
| govig build | Build Vite into dist/app with production settings |
| govig build product stage or prod | Export Expo web for the selected environment |
| govig deploy stage or prod | Build and deploy Go and Vite to App Engine |
| govig bootstrap-admin --email=ADDRESS | Create or update the first admin |
| govig seed-pages | Insert starter pages whose slugs are missing |

Without --project, both commands call the local API. Add --project=PROJECT_ID to write the first admin or the starter pages into a Google Cloud project. The running API reads those same records. Add --overwrite to seed-pages to replace starter pages that already exist. Add --password-reset to set a new admin password and sign that admin out of current sessions.

## Repository layout

| Path | Contents |
| --- | --- |
| cmd/govig/ | CLI commands and deployment configuration |
| feature/ | Domain schemas, resolvers, tasks, and Vite screens |
| model/, service/, cache/ | Datastore kinds, shared services, and memcache |
| src/ | Vite shell and GraphQL client |
| apps/mobile/ | Expo Router, Tamagui, and the product GraphQL client |
| config/ | Committed settings for dev, stage, and prod |
| env/ | Local JWT keys and service secrets |
| docs/ | Implementation guides and operating procedures |

## Object storage

Set OBJECT_BUCKET to use the shared helpers for storing and deleting images in Cloud Storage. Add an authorized upload handler in your domain if your app needs uploads.

## Configuration

PUBLIC_BASE_URL is the site origin used in account links. CORS_ORIGINS lists the websites that may call the API from a browser. An empty value allows every website. Set it before a stage or production deploy. See [Hosting](/hosting). EXPO_ACCOUNT is on or off. It shows or hides Expo sign-in and protected pages. It does not change Vite sign-in. EXPO_PUBLIC_API_URL is the GraphQL URL baked into the Expo website. EXPO_PUBLIC_SITE_URL is the public site origin used for canonical links. Keep JWT keys, the task queue secret, and the Bird API key in that environment’s secret directory.
`

const operateMarkdown = `## Background jobs

The email queue sends account mail through Bird. The default queue handles other work. Both queues allow five automatic retries. Cron removes expired sessions and verification records every 24 hours.

Open **Jobs** at /govig/jobs to see status and attempts. A mail row also shows the address that received the message. An email-change confirmation shows the new address. The notice to the previous inbox shows that old address. The list does not store the message text, the one-time code, or the reset link. Older rows have no address.

A successful email job means Bird accepted the message. The email queue retries a failed send on its own. The Retry button is only for a failed expire-tokens job, and it requires job Admin. To send a new code or link, use the account screen.

## Logs and cache

Go writes structured JSON request and event logs. In Cloud Logging, filter by event, operation, or transaction ID. GraphQL errors can appear even when the HTTP status is 200.

A cache miss can require a session refresh. A scope change clears the cached permission list. The **Devices** tool can raise the limit for new device registrations. The default is 20 new devices per IP address each hour. The override lasts four hours, accepts a limit up to 500, and lives only in memcache.

## Analytics

Expo web sends GA4 page views for published CMS pages when you set a measurement ID. The Vite shell supports Google Ads. Both web apps support Search Console verification. Server-side GA4 helpers require a measurement ID, an API secret, and a client ID.

## Tests

Run go test ./... for the Go suite and npm test for frontend unit tests. Go persistence tests use an isolated local App Engine Datastore.

Build Vite before you run npm run test:smoke. The smoke harness exports Expo web and tests CMS publishing and OTP sign-in with Chromium. For setup commands, see docs/testing.md in the repository.
`
