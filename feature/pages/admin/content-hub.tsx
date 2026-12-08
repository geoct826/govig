import { useRef, useState } from "react"
import { useMutation, useQuery, type CombinedError } from "urql"

import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { PermAdmin, scopeAllows, sessionScopesQuery } from "@/lib/scopes"
import {
  blockCreateMutation,
  blockDeleteMutation,
  blockUpdateMutation,
  pageBlocksQuery,
  pageCreateMutation,
  pageDeleteMutation,
  pageUpdateMutation,
  pagesQuery,
} from "../operations"
import { pathFromSlug } from "../slug"

function Pagination({
  label,
  cursors,
  next,
  disabled,
  onChange,
}: {
  label: string
  cursors: string[]
  next?: string
  disabled: boolean
  onChange: (cursors: string[]) => void
}) {
  if (cursors.length === 1 && !next) return null
  return (
    <nav aria-label={label} className="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        size="sm"
        variant="outline"
        disabled={disabled || cursors.length === 1}
        onClick={() => onChange(cursors.slice(0, -1))}
      >
        Previous
      </Button>
      <span className="text-sm text-muted-foreground">
        Page {cursors.length}
      </span>
      <Button
        type="button"
        size="sm"
        variant="outline"
        disabled={disabled || !next}
        onClick={() => next && onChange([...cursors, next])}
      >
        Next
      </Button>
    </nav>
  )
}

export function ContentAdminPage() {
  const [pageCursors, setPageCursors] = useState([""])
  const [blockPaging, setBlockPaging] = useState({ pageId: "", cursors: [""] })
  const pageCursor = pageCursors.at(-1) ?? ""
  const [pagesResult, reexecutePages] = useQuery({
    query: pagesQuery,
    variables: { limit: 100, cursor: pageCursor },
  })
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const canDelete = scopeAllows(
    scopesResult.data?.session?.scopes,
    "page",
    PermAdmin
  )
  const [selectedId, setSelectedId] = useState("")
  const [creating, setCreating] = useState(false)
  const inFlight = useRef(false)
  const [feedback, setFeedback] = useState({
    target: "",
    pending: false,
    error: "",
  })
  const [createPageResult, createPage] = useMutation(pageCreateMutation)
  const created = createPageResult.data?.pageCreate
  const pageList =
    pagesResult.operation?.variables.cursor === pageCursor
      ? pagesResult.data?.pages
      : undefined
  const listed = pageList?.items ?? []
  const items =
    created &&
    selectedId === created.id &&
    !listed.some((page) => page.id === created.id)
      ? [...listed, created]
      : listed
  const selected = items.find((page) => page.id === selectedId) ?? items[0]
  const blockCursors =
    blockPaging.pageId === selected?.id ? blockPaging.cursors : [""]
  const blockCursor = blockCursors.at(-1) ?? ""
  const [blocksResult, reexecuteBlocks] = useQuery({
    query: pageBlocksQuery,
    variables: {
      pageId: selected?.id ?? "",
      cursor: blockCursor,
      unpublished: true,
    },
    pause: !selected?.id,
  })
  const [, updatePage] = useMutation(pageUpdateMutation)
  const [, deletePage] = useMutation(pageDeleteMutation)
  const [, createBlock] = useMutation(blockCreateMutation)
  const [, updateBlock] = useMutation(blockUpdateMutation)
  const [, deleteBlock] = useMutation(blockDeleteMutation)
  const blockList =
    blocksResult.operation?.variables.pageId === selected?.id &&
    blocksResult.operation?.variables.cursor === blockCursor
      ? blocksResult.data?.pageBlocks
      : undefined
  const blocks = blockList?.items ?? []

  async function run<T>(
    target: string,
    mutate: () => Promise<{ data?: T; error?: CombinedError }>,
    onSaved: (data: T) => void
  ) {
    if (inFlight.current) return
    inFlight.current = true
    setFeedback({ target, pending: true, error: "" })
    let error = ""
    try {
      const result = await mutate()
      if (result.error || !result.data) {
        error = requestError(result.error) || "Could not save the change."
      } else {
        onSaved(result.data)
      }
    } catch {
      error = "Could not save the change. Try again."
    } finally {
      inFlight.current = false
      setFeedback({ target, pending: false, error })
    }
  }

  function errorFor(target: string) {
    if (feedback.target !== target || !feedback.error) return null
    return (
      <div role="alert">
        <FormMessage tone="error">{feedback.error}</FormMessage>
      </div>
    )
  }

  const reloadPages = () => reexecutePages({ requestPolicy: "network-only" })
  const reloadBlocks = () => reexecuteBlocks({ requestPolicy: "network-only" })

  function selectPage(id: string) {
    setSelectedId(id)
    setBlockPaging({ pageId: id, cursors: [""] })
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
      <header className="flex flex-col gap-2 border-b border-plan/30 pb-5">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Content
        </h1>
        <Button
          type="button"
          className="self-start"
          disabled={creating || feedback.pending}
          onClick={() => {
            setFeedback({ target: "", pending: false, error: "" })
            setCreating(true)
          }}
        >
          New page
        </Button>
      </header>

      {creating && (
        <form
          aria-label="New page"
          className="flex flex-col gap-3 border-b border-plan/30 pb-5"
          onSubmit={(event) => {
            event.preventDefault()
            const form = new FormData(event.currentTarget)
            void run(
              "create",
              () =>
                createPage({
                  input: {
                    title: String(form.get("title")).trim(),
                    slug: String(form.get("slug")).trim(),
                    lead: "",
                    sortOrder: 0,
                    published: false,
                    nav: false,
                  },
                }),
              ({ pageCreate }) => {
                setCreating(false)
                selectPage(pageCreate.id)
                if (pageCursor) setPageCursors([""])
                else reloadPages()
              }
            )
          }}
        >
          <label className="flex flex-col gap-1 text-sm">
            New page title
            <input
              name="title"
              required
              className="rounded border border-plan/40 px-2 py-1.5"
            />
          </label>
          <label className="flex flex-col gap-1 text-sm">
            New page slug
            <input
              name="slug"
              required
              className="rounded border border-plan/40 px-2 py-1.5"
            />
          </label>
          {errorFor("create")}
          <div className="flex gap-2">
            <Button type="submit" disabled={feedback.pending}>
              Create draft
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={feedback.pending}
              onClick={() => setCreating(false)}
            >
              Cancel
            </Button>
          </div>
        </form>
      )}

      <div className="grid gap-6 md:grid-cols-[14rem_minmax(0,1fr)]">
        <div className="flex flex-col gap-2">
          {pagesResult.fetching && !pageList && (
            <FormMessage tone="muted">Loading pages…</FormMessage>
          )}
          {pagesResult.error && !pagesResult.fetching && (
            <>
              <FormMessage tone="error">
                {requestError(pagesResult.error)}
              </FormMessage>
              <Button
                type="button"
                size="sm"
                variant="outline"
                className="self-start"
                onClick={reloadPages}
              >
                Retry pages
              </Button>
            </>
          )}
          {items.length === 0 &&
            !pagesResult.fetching &&
            !pagesResult.error && (
              <FormMessage tone="muted">
                {pageCursor ? "No pages on this result page." : "No pages yet."}
              </FormMessage>
            )}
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
                  disabled={feedback.pending || pagesResult.fetching}
                  onClick={() => selectPage(page.id)}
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
          <Pagination
            label="CMS pages"
            cursors={pageCursors}
            next={pageList?.nextCursor}
            disabled={feedback.pending || pagesResult.fetching}
            onChange={(cursors) => {
              selectPage("")
              setPageCursors(cursors)
            }}
          />
        </div>

        {selected ? (
          <div className="flex flex-col gap-6">
            <form
              key={selected.id}
              className="flex flex-col gap-3"
              onSubmit={(event) => {
                event.preventDefault()
                const form = new FormData(event.currentTarget)
                void run(
                  selected.id,
                  () =>
                    updatePage({
                      id: selected.id,
                      input: {
                        slug: String(form.get("slug") ?? ""),
                        title: String(form.get("title") ?? ""),
                        lead: String(form.get("lead") ?? ""),
                        sortOrder: Number(form.get("sortOrder") ?? 0),
                        published: form.get("published") === "on",
                        nav: form.get("nav") === "on",
                      },
                    }),
                  reloadPages
                )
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
              <p className="text-sm text-muted-foreground">
                Changes to this page and its blocks appear on the public website
                after the next Expo web build and deploy.
              </p>
              <label className="flex items-center gap-2 text-sm">
                <input
                  name="nav"
                  type="checkbox"
                  defaultChecked={selected.nav}
                />
                Show in nav
              </label>
              {errorFor(selected.id)}
              <div className="flex flex-wrap gap-2">
                <Button type="submit" disabled={feedback.pending}>
                  Save page
                </Button>
                <span className="inline-flex items-center text-sm text-plan">
                  Product path{" "}
                  <code className="ml-1 rounded bg-muted px-1 py-0.5 text-xs">
                    {pathFromSlug(selected.slug)}
                  </code>
                </span>
                {canDelete ? (
                  <Button
                    type="button"
                    variant="outline"
                    disabled={feedback.pending}
                    onClick={() => {
                      void run(
                        selected.id,
                        () => deletePage({ id: selected.id }),
                        () => {
                          selectPage("")
                          reloadPages()
                        }
                      )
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
                  disabled={
                    feedback.pending ||
                    blocksResult.fetching ||
                    !!blocksResult.error
                  }
                  onClick={() => {
                    void run(
                      `add:${selected.id}`,
                      () =>
                        createBlock({
                          input: {
                            pageId: selected.id,
                            kind: "MARKDOWN",
                            sortOrder: Math.min(
                              2147483647,
                              (blocks.at(-1)?.sortOrder ?? -10) + 10
                            ),
                            published: false,
                            propsJson: JSON.stringify({
                              body: "## New block\n\nEdit me.",
                            }),
                          },
                        }),
                      reloadBlocks
                    )
                  }}
                >
                  Add markdown
                </Button>
              </div>
              {errorFor(`add:${selected.id}`)}
              {blocksResult.fetching && !blockList && (
                <FormMessage tone="muted">Loading blocks…</FormMessage>
              )}
              {blocksResult.error && !blocksResult.fetching && (
                <>
                  <FormMessage tone="error">
                    {requestError(blocksResult.error)}
                  </FormMessage>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    className="self-start"
                    onClick={reloadBlocks}
                  >
                    Retry blocks
                  </Button>
                </>
              )}
              {!blocksResult.fetching &&
                !blocksResult.error &&
                blocks.length === 0 && (
                  <FormMessage tone="muted">
                    {blockCursor
                      ? "No blocks on this result page."
                      : "No blocks yet."}
                  </FormMessage>
                )}
              <Pagination
                label="CMS blocks"
                cursors={blockCursors}
                next={blockList?.nextCursor}
                disabled={feedback.pending || blocksResult.fetching}
                onChange={(cursors) =>
                  setBlockPaging({ pageId: selected.id, cursors })
                }
              />
              {blocks.map((block) => (
                <form
                  key={block.id}
                  className="flex flex-col gap-2 border border-plan/30 p-3"
                  onSubmit={(event) => {
                    event.preventDefault()
                    const form = new FormData(event.currentTarget)
                    void run(
                      block.id,
                      () =>
                        updateBlock({
                          id: block.id,
                          input: {
                            pageId: block.pageId,
                            kind: String(form.get("kind") ?? block.kind) as
                              "MARKDOWN" | "LIST" | "STEPS" | "HERO" | "CTA",
                            sortOrder: Number(form.get("sortOrder") ?? 0),
                            published: form.get("published") === "on",
                            propsJson: String(form.get("propsJson") ?? ""),
                          },
                        }),
                      reloadBlocks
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
                      className="rounded border border-plan/40 px-2 py-1.5 font-mono text-xs"
                    />
                  </label>
                  {errorFor(block.id)}
                  <div className="flex gap-2">
                    <Button type="submit" disabled={feedback.pending}>
                      Save block
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      disabled={feedback.pending}
                      onClick={() => {
                        void run(
                          block.id,
                          () => deleteBlock({ id: block.id }),
                          reloadBlocks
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
    </div>
  )
}
