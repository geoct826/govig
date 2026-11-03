import type { ReactNode } from "react"

export function DocPage({
  title,
  lead,
  children,
}: {
  title: string
  lead?: string
  children: ReactNode
}) {
  return (
    <article className="mx-auto flex w-full max-w-3xl flex-col gap-10">
      <header className="flex flex-col gap-3 border-b border-plan/30 pb-6">
        <h1 className="font-heading text-3xl font-semibold tracking-tight text-balance">
          {title}
        </h1>
        {lead ? (
          <p className="max-w-prose text-base leading-7 text-plan">{lead}</p>
        ) : null}
      </header>
      {children}
    </article>
  )
}

export function DocSection({
  title,
  children,
}: {
  title: string
  children: ReactNode
}) {
  return (
    <section className="flex flex-col gap-3">
      <h2 className="font-heading text-xl font-semibold tracking-tight">
        {title}
      </h2>
      <div className="flex max-w-prose flex-col gap-3 text-sm leading-7">
        {children}
      </div>
    </section>
  )
}

export function DocLink({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      className="font-medium text-foreground underline decoration-plan/50 underline-offset-4 hover:decoration-plan"
    >
      {children}
    </a>
  )
}

export function DocSteps({ steps }: { steps: ReactNode[] }) {
  return (
    <ol className="list-decimal space-y-3 pl-5 marker:font-mono marker:text-plan">
      {steps.map((step, i) => (
        <li key={i}>{step}</li>
      ))}
    </ol>
  )
}
