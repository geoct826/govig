import DOMPurify from "dompurify"
import { marked } from "marked"

export type SiteBlock = {
  id: string
  kind: string
  propsJson: string
}

type HeroLink = { label: string; href: string }

function parseProps<T>(raw: string): T | null {
  try {
    return JSON.parse(raw) as T
  } catch {
    return null
  }
}

function MarkdownBody({ body }: { body: string }) {
  const html = DOMPurify.sanitize(marked.parse(body, { async: false }) as string)
  return (
    <div
      className="prose prose-neutral max-w-none dark:prose-invert"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  )
}

export function BlockView({ block }: { block: SiteBlock }) {
  const kind = block.kind.toLowerCase()
  if (kind === "markdown") {
    const props = parseProps<{ body: string }>(block.propsJson)
    if (!props?.body) return null
    return <MarkdownBody body={props.body} />
  }
  if (kind === "list") {
    const props = parseProps<{ title?: string; items: string[] }>(block.propsJson)
    if (!props?.items?.length) return null
    return (
      <section className="flex flex-col gap-3">
        {props.title ? (
          <h2 className="font-heading text-2xl font-semibold tracking-tight">
            {props.title}
          </h2>
        ) : null}
        <ul className="list-disc space-y-2 pl-5 text-sm leading-6">
          {props.items.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
      </section>
    )
  }
  if (kind === "steps") {
    const props = parseProps<{ title?: string; steps: string[] }>(block.propsJson)
    if (!props?.steps?.length) return null
    return (
      <section className="flex flex-col gap-3">
        {props.title ? (
          <h2 className="font-heading text-2xl font-semibold tracking-tight">
            {props.title}
          </h2>
        ) : null}
        <ol className="list-decimal space-y-2 pl-5 text-sm leading-6">
          {props.steps.map((step) => (
            <li key={step}>{step}</li>
          ))}
        </ol>
      </section>
    )
  }
  if (kind === "hero") {
    const props = parseProps<{
      headline: string
      tagline?: string
      imageUrl?: string
      primary?: HeroLink
      secondary?: HeroLink
    }>(block.propsJson)
    if (!props?.headline) return null
    return (
      <header className="flex flex-col gap-4">
        {props.imageUrl ? (
          <img
            src={props.imageUrl}
            alt=""
            className="max-h-64 w-full object-cover"
          />
        ) : null}
        <h1 className="font-heading text-4xl font-semibold tracking-tight sm:text-5xl">
          {props.headline}
        </h1>
        {props.tagline ? (
          <p className="max-w-xl text-lg leading-7 text-plan">{props.tagline}</p>
        ) : null}
        <div className="flex flex-wrap gap-3">
          {props.primary ? (
            <a
              href={props.primary.href}
              className="inline-flex items-center bg-callout px-5 py-2.5 text-sm font-semibold text-callout-foreground"
            >
              {props.primary.label}
            </a>
          ) : null}
          {props.secondary ? (
            <a
              href={props.secondary.href}
              className="inline-flex items-center border border-plan/50 px-5 py-2.5 text-sm font-semibold"
            >
              {props.secondary.label}
            </a>
          ) : null}
        </div>
      </header>
    )
  }
  if (kind === "cta") {
    const props = parseProps<{ title: string; label: string; href: string }>(
      block.propsJson
    )
    if (!props?.title || !props.label || !props.href) return null
    return (
      <section className="flex flex-col gap-3 border border-plan/40 bg-card/60 p-5">
        <h2 className="font-heading text-2xl font-semibold tracking-tight">
          {props.title}
        </h2>
        <a
          href={props.href}
          className="inline-flex w-fit items-center bg-callout px-5 py-2.5 text-sm font-semibold text-callout-foreground"
        >
          {props.label}
        </a>
      </section>
    )
  }
  return null
}

export function SitePageReader({
  title,
  lead,
  blocks,
  empty,
}: {
  title?: string
  lead?: string
  blocks: SiteBlock[]
  empty?: boolean
}) {
  if (empty) {
    return (
      <div className="mx-auto flex max-w-2xl flex-col gap-3 py-12">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Govig
        </h1>
        <p className="text-sm text-muted-foreground">
          No published pages yet. Run{" "}
          <code className="rounded bg-muted px-1 py-0.5 text-xs">
            govig seed-pages
          </code>{" "}
          while the API is running.
        </p>
      </div>
    )
  }
  return (
    <article className="mx-auto flex w-full max-w-3xl flex-col gap-8">
      {title && !blocks.some((b) => b.kind.toLowerCase() === "hero") ? (
        <header className="flex flex-col gap-2">
          <h1 className="font-heading text-3xl font-semibold tracking-tight">
            {title}
          </h1>
          {lead ? <p className="text-lg leading-7 text-plan">{lead}</p> : null}
        </header>
      ) : null}
      {blocks.map((block) => (
        <BlockView key={block.id} block={block} />
      ))}
    </article>
  )
}
