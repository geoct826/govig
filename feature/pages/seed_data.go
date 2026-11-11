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
				Lead: "A modern platform for agentic development of full-function SPAs — clean and extensible.",
				SortOrder: 0, Published: true, Nav: true,
			},
			Blocks: []model.SiteBlock{
				{
					Kind: model.BlockHero, SortOrder: 0, Published: true,
					PropsJSON: mustProps(model.HeroBlockProps{
						Headline: "Govig",
						Tagline:  "A modern platform for agentic development of full-function SPAs — clean and extensible.",
						Primary:  &model.HeroLinkProps{Label: "Get started", Href: "/get-started"},
					}),
				},
				{
					Kind: model.BlockList, SortOrder: 10, Published: true,
					PropsJSON: mustProps(model.ListBlockProps{
						Title: "Project plan",
						Items: []string{
							"Shell — one product chrome for docs, product, and admin.",
							"Features — domain folders register pages without forking the shell.",
							"Hosting — App Engine, Datastore, queues, and deploy.",
							"Account — people, sessions, overlays, and admin.",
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
		docPage("get-started", "Get started", 10,
			"Install the toolchain, run locally, and create the first admin.",
			getStartedMarkdown,
			[]string{
				"Install Go 1.25, Node, a Java 25+ JRE, and the Cloud SDK.",
				"Run `go install ./cmd/govig` from the repo root.",
				"Create JWT keys under `env/dev/`.",
				"Start with `govig dev`, then `govig bootstrap-admin --email=…`.",
			}),
		docPage("hosting", "Hosting", 20,
			"App Engine Standard (go125), Datastore, queues, cron, and deploy.",
			hostingMarkdown, nil),
		docPage("concepts", "Concepts", 40,
			"Domains, GraphQL, data, sessions, authorization, and background work.",
			conceptsMarkdown, nil),
		docPage("building", "Building", 50,
			"What a domain can register: pages, admin, GraphQL, and tasks.",
			buildingMarkdown, nil),
		docPage("reference", "Reference", 70,
			"CLI, layout, environment, GraphQL habits, and task paths.",
			referenceMarkdown, nil),
		docPage("operate", "Operate", 80,
			"Logging, cache, analytics, tests, and troubleshooting.",
			operateMarkdown, nil),
	}
}

func docPage(slug, title string, order int32, lead, body string, steps []string) SeedPage {
	blocks := []model.SiteBlock{}
	sort := int32(0)
	if len(steps) > 0 {
		blocks = append(blocks, model.SiteBlock{
			Kind: model.BlockSteps, SortOrder: sort, Published: true,
			PropsJSON: mustProps(model.StepsBlockProps{Title: "Steps", Steps: steps}),
		})
		sort += 10
	}
	blocks = append(blocks, model.SiteBlock{
		Kind: model.BlockMarkdown, SortOrder: sort, Published: true,
		PropsJSON: mustProps(model.MarkdownBlockProps{Body: body}),
	})
	return SeedPage{
		Page: model.SitePage{
			Id: slug, Slug: slug, Title: title, Lead: lead,
			SortOrder: order, Published: true, Nav: true,
		},
		Blocks: blocks,
	}
}

const homeMarkdown = `## Why App Engine

Govig targets App Engine Standard. Datastore, task queues, cron, and memcache are the platform seams the product uses.

## Stack

Go API, GraphQL, Vite React shell, and domain folders under feature/.

## What this site includes

Public docs (after seed), Account flows, Admin hub, and a pages CMS for this Home content.

## Next

Open [Get started](/get-started) to install and run locally.
`

const getStartedMarkdown = `## Prerequisites

Go 1.25, Node, Java 25+ JRE, and the Google Cloud SDK with the App Engine Go component.

## Install the CLI

From the repo root: ` + "`go install ./cmd/govig`" + `.

## JWT keys

Create ` + "`env/dev/private.key`" + ` and ` + "`public.key`" + `. See docs/config.md.

## Run locally

` + "`govig dev`" + ` starts the App Engine and Vite servers.

## First admin

` + "`govig bootstrap-admin --email=you@example.com`" + ` while the API is running.

## First deploy

Fill ` + "`GCP_PROJECT`" + ` in config/stage.env or config/prod.env, then ` + "`govig deploy stage`" + ` or ` + "`govig deploy prod`" + `. See docs/deploy.md.
`

const hostingMarkdown = `## What App Engine provides

Runtime go125, Datastore, memcache, task queues, and cron.

## app.yaml

Handlers for static assets and the Go catch-all. Runtime config comes from config/<env>.env at start or deploy.

## Local App Engine

` + "`govig dev`" + ` uses ` + "`dev_appserver.py`" + ` and a local file Datastore.

## Deploy

` + "`govig deploy stage`" + ` and ` + "`govig deploy prod`" + ` build with that env’s config and upload only ` + "`env/<env>/`" + `. Details: docs/deploy.md.
`

const conceptsMarkdown = `## Features

A domain is a folder under feature/. It can register GraphQL, tasks, product pages, admin pages, and header items.

## GraphQL

Root fields are classified in feature/root_auth.go. Domain schema slices are concatenated by wiregen.

## Data model

Shared kinds live in model/. Domain-only kinds and copy stay in feature/<name>/store/.

## Sessions

Access token in the client; refresh cookie on /graphql. See docs/account-flow.md.

## Authorization

Scope models and levels Read, Write, and Admin. Accounts admin is at /admin/accounts.
`

const buildingMarkdown = `## Domain folder

schema.graphql, resolver, scopes.go, tasks Mount, mount.tsx, admin-page.tsx, forms/.

## Pages

mount.tsx registers path, label, order, and optional nav/chrome/signedIn.

## Client navigation

Same-origin links use navigate() without a full reload. Account overlays live under /account/….

## Admin

admin-page.tsx registers tools under /admin…. The hub at /admin lists tools the shell allows.
`

const referenceMarkdown = `## CLI

` + "`govig dev`" + `, ` + "`govig build`" + `, ` + "`govig deploy <stage|prod>`" + `, ` + "`govig bootstrap-admin`" + `, ` + "`govig seed-pages`" + `.

## Layout

cmd/govig, feature/, model/, service/, src/, config/, env/, docs/.

## GraphQL habits

Classify every root field. Export scope model names. Prefer require helpers over hand-rolled checks.
`

const operateMarkdown = `## Logging

JSON lines for Cloud Logging. See docs/logging.md.

## Cache

Memcache access grants and scope lists. See docs/cache.md.

## Analytics

GA4 and Ads when configured. See docs/analytics.md.

## Testing

` + "`go test ./...`" + ` and ` + "`npm test`" + `. Datastore tests use dstest. See docs/testing.md.
`