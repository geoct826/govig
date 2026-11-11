import { useState } from "react"
import { useMutation, useQuery } from "urql"

import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { PermAdmin, scopeAllows, sessionScopesQuery } from "@/lib/scopes"
import {
  blockCreateMutation,
  blockDeleteMutation,
  blockUpdateMutation,
  pageBlocksQuery,
  pageDeleteMutation,
  pageUpdateMutation,
  pagesQuery,
} from "../operations"
import { pathFromSlug } from "../slug"

export function ContentAdminPage() {
  const [pagesResult, reexecutePages] = useQuery({
    query: pagesQuery,
    variables: { limit: 100 },
  })
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const canDelete = scopeAllows(
    scopesResult.data?.session?.scopes,
    "page",
    PermAdmin
  )
  const [selectedId, setSelectedId] = useState("")
  const items = pagesResult.data?.pages.items ?? []
  const selected = items.find((page) => page.id === selectedId) ?? items[0]
  const [blocksResult, reexecuteBlocks] = useQuery({
    query: pageBlocksQuery,
    variables: { pageId: selected?.id ?? "", unpublished: true },
    pause: !selected?.id,
  })
  const [, updatePage] = useMutation(pageUpdateMutation)
  const [, deletePage] = useMutation(pageDeleteMutation)
  const [, createBlock] = useMutation(blockCreateMutation)
  const [, updateBlock] = useMutation(blockUpdateMutation)
  const [, deleteBlock] = useMutation(blockDeleteMutation)

  if (pagesResult.fetching && !pagesResult.data) {
    return <FormMessage tone="muted">Contacting the API…</FormMessage>
  }
  if (pagesResult.error) {
    return (
      <FormMessage tone="error">{requestError(pagesResult.error)}</FormMessage>
    )
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
      <header className="flex flex-col gap-2 border-b border-plan/30 pb-5">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Content
        </h1>
        <p className="text-sm text-plan">
          Edit CMS pages. Seed with{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig seed-pages
          </code>
          .
        </p>
      </header>

      {items.length === 0 ? (
        <FormMessage tone="muted">No pages yet.</FormMessage>
      ) : (
        <div className="grid gap-6 md:grid-cols-[14rem_1fr]">
          <ul className="flex flex-col gap-1 border-r border-plan/25 pr-3">
            {items.map((page) => (
              <li key={page.id}>
                <button
                  type="button"
                  className={`w-full rounded-sm px-2 py-2 text-left text-sm ${
                    selected?.id === page.id
                      ? "bg-sidebar-accent font-semibold"
                      : "hover:bg-sidebar-accent/60"
                  }`}
                  onClick={() => setSelectedId(page.id)}
                >
                  {page.title}
                  {!page.published ? (
                    <span className="ml-1 text-xs text-muted-foreground">
                      (draft)
                    </span>
                  ) : null}
                </button>
              </li>
            ))}
          </ul>

          {selected ? (
            <div className="flex flex-col gap-6">
              <form
                className="flex flex-col gap-3"
                onSubmit={(event) => {
                  event.preventDefault()
                  const form = new FormData(event.currentTarget)
                  void updatePage({
                    id: selected.id,
                    input: {
                      slug: String(form.get("slug") ?? ""),
                      title: String(form.get("title") ?? ""),
                      lead: String(form.get("lead") ?? ""),
                      sortOrder: Number(form.get("sortOrder") ?? 0),
                      published: form.get("published") === "on",
                      nav: form.get("nav") === "on",
                    },
                  }).then(() => reexecutePages({ requestPolicy: "network-only" }))
                }}
              >
                <label className="flex flex-col gap-1 text-sm">
                  Title
                  <input
                    name="title"
                    defaultValue={selected.title}
                    className="rounded border border-plan/40 px-2 py-1.5"
                  />
                </label>
                <label className="flex flex-col gap-1 text-sm">
                  Slug
                  <input
                    name="slug"
                    defaultValue={selected.slug}
                    className="rounded border border-plan/40 px-2 py-1.5"
                  />
                </label>
                <label className="flex flex-col gap-1 text-sm">
                  Lead
                  <textarea
                    name="lead"
                    defaultValue={selected.lead}
                    rows={2}
                    className="rounded border border-plan/40 px-2 py-1.5"
                  />
                </label>
                <label className="flex flex-col gap-1 text-sm">
                  Sort order
                  <input
                    name="sortOrder"
                    type="number"
                    defaultValue={selected.sortOrder}
                    className="rounded border border-plan/40 px-2 py-1.5"
                  />
                </label>
                <label className="flex items-center gap-2 text-sm">
                  <input
                    name="published"
                    type="checkbox"
                    defaultChecked={selected.published}
                  />
                  Published
                </label>
                <label className="flex items-center gap-2 text-sm">
                  <input name="nav" type="checkbox" defaultChecked={selected.nav} />
                  Show in nav
                </label>
                <div className="flex flex-wrap gap-2">
                  <Button type="submit">Save page</Button>
                  <a
                    href={pathFromSlug(selected.slug)}
                    className="inline-flex items-center text-sm text-plan underline-offset-4 hover:underline"
                  >
                    View
                  </a>
                  {canDelete ? (
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        void deletePage({ id: selected.id }).then(() => {
                          setSelectedId("")
                          reexecutePages({ requestPolicy: "network-only" })
                        })
                      }}
                    >
                      Delete page
                    </Button>
                  ) : null}
                </div>
              </form>

              <section className="flex flex-col gap-3">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="font-heading text-xl font-semibold">Blocks</h2>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => {
                      void createBlock({
                        input: {
                          pageId: selected.id,
                          kind: "MARKDOWN",
                          sortOrder: (blocksResult.data?.pageBlocks.items.length ?? 0) * 10,
                          published: true,
                          propsJson: JSON.stringify({ body: "## New block\n\nEdit me." }),
                        },
                      }).then(() =>
                        reexecuteBlocks({ requestPolicy: "network-only" })
                      )
                    }}
                  >
                    Add markdown
                  </Button>
                </div>
                {(blocksResult.data?.pageBlocks.items ?? []).map((block) => (
                  <form
                    key={block.id}
                    className="flex flex-col gap-2 border border-plan/30 p-3"
                    onSubmit={(event) => {
                      event.preventDefault()
                      const form = new FormData(event.currentTarget)
                      void updateBlock({
                        id: block.id,
                        input: {
                          pageId: selected.id,
                          kind: (String(form.get("kind") ?? block.kind) as
                            | "MARKDOWN"
                            | "LIST"
                            | "STEPS"
                            | "HERO"
                            | "CTA"),
                          sortOrder: Number(form.get("sortOrder") ?? 0),
                          published: form.get("published") === "on",
                          propsJson: String(form.get("propsJson") ?? ""),
                        },
                      }).then(() =>
                        reexecuteBlocks({ requestPolicy: "network-only" })
                      )
                    }}
                  >
                    <div className="flex flex-wrap gap-3 text-sm">
                      <label className="flex flex-col gap-1">
                        Kind
                        <select
                          name="kind"
                          defaultValue={block.kind}
                          className="rounded border border-plan/40 px-2 py-1.5"
                        >
                          <option value="MARKDOWN">MARKDOWN</option>
                          <option value="LIST">LIST</option>
                          <option value="STEPS">STEPS</option>
                          <option value="HERO">HERO</option>
                          <option value="CTA">CTA</option>
                        </select>
                      </label>
                      <label className="flex flex-col gap-1">
                        Sort
                        <input
                          name="sortOrder"
                          type="number"
                          defaultValue={block.sortOrder}
                          className="w-24 rounded border border-plan/40 px-2 py-1.5"
                        />
                      </label>
                      <label className="flex items-center gap-2">
                        <input
                          name="published"
                          type="checkbox"
                          defaultChecked={block.published}
                        />
                        Published
                      </label>
                    </div>
                    <label className="flex flex-col gap-1 text-sm">
                      Props JSON
                      <textarea
                        name="propsJson"
                        defaultValue={block.propsJson}
                        rows={6}
                        className="font-mono text-xs rounded border border-plan/40 px-2 py-1.5"
                      />
                    </label>
                    <div className="flex gap-2">
                      <Button type="submit">Save block</Button>
                      <Button
                        type="button"
                        variant="outline"
                        onClick={() => {
                          void deleteBlock({ id: block.id }).then(() =>
                            reexecuteBlocks({ requestPolicy: "network-only" })
                          )
                        }}
                      >
                        Delete
                      </Button>
                    </div>
                  </form>
                ))}
              </section>
            </div>
          ) : null}
        </div>
      )}
    </div>
  )
}
