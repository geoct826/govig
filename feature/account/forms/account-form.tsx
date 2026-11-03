import type { ComponentProps, FormEvent, ReactNode } from "react"
import { X } from "lucide-react"

import { accountCopy } from "./copy"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { FormMessage } from "@/components/ui/form-message"

const fieldClass =
  "h-8 w-full rounded-sm border border-plan/40 bg-transparent px-2.5 text-sm outline-none focus-visible:border-plan focus-visible:ring-3 focus-visible:ring-plan/30"

export function formValues(event: FormEvent<HTMLFormElement>) {
  event.preventDefault()
  const data = new FormData(event.currentTarget)
  return (name: string) => String(data.get(name) ?? "")
}

export function AccountCard({
  title,
  description,
  onClose,
  children,
}: {
  title: string
  description?: string
  onClose?: () => void
  children?: ReactNode
}) {
  return (
    <Card className="relative w-full max-w-md">
      {onClose ? (
        <button
          type="button"
          aria-label={accountCopy.close}
          className="absolute top-3 right-3 rounded-md p-1 text-muted-foreground hover:bg-muted"
          onClick={onClose}
        >
          <X className="size-4" />
        </button>
      ) : null}
      <CardHeader className={onClose ? "pr-8" : undefined}>
        <CardTitle>{title}</CardTitle>
        {description ? <CardDescription>{description}</CardDescription> : null}
      </CardHeader>
      {children ? (
        <CardContent className="flex flex-col gap-3">{children}</CardContent>
      ) : null}
    </Card>
  )
}

export function AccountForm({
  title,
  description,
  error,
  pending,
  submitLabel,
  onSubmit,
  onClose,
  children,
  footer,
}: {
  title: string
  description?: string
  error?: string
  pending?: boolean
  submitLabel: string
  onSubmit: (event: FormEvent<HTMLFormElement>) => void
  onClose?: () => void
  children: ReactNode
  footer?: ReactNode
}) {
  return (
    <AccountCard title={title} description={description} onClose={onClose}>
      <form className="flex flex-col gap-3" onSubmit={onSubmit}>
        {children}
        {error ? <FormMessage tone="error">{error}</FormMessage> : null}
        <Button type="submit" disabled={pending}>
          {submitLabel}
        </Button>
      </form>
      {footer}
    </AccountCard>
  )
}

export function Field({
  label,
  ...props
}: { label: string } & ComponentProps<"input">) {
  const id = props.id ?? props.name
  return (
    <label className="flex flex-col gap-1 text-sm" htmlFor={id}>
      <span className="font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
        {label}
      </span>
      <input id={id} className={fieldClass} {...props} />
    </label>
  )
}

export function AcceptedNotice() {
  return <FormMessage>{accountCopy.accepted}</FormMessage>
}

export function AccountLinks({
  links,
}: {
  links: { href: string; label: string }[]
}) {
  return (
    <p className="flex gap-3 text-sm text-muted-foreground">
      {links.map((link) => (
        <a
          key={link.href}
          className="text-foreground underline decoration-plan/50 underline-offset-4 hover:decoration-plan"
          href={link.href}
        >
          {link.label}
        </a>
      ))}
    </p>
  )
}
