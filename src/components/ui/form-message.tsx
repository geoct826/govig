import type { ReactNode } from "react"
import { cn } from "cn"

export function FormMessage({
  tone = "default",
  className,
  children,
}: {
  tone?: "default" | "muted" | "error"
  className?: string
  children: ReactNode
}) {
  return (
    <p
      className={cn(
        "text-sm",
        tone === "error"
          ? "text-destructive"
          : tone === "muted"
            ? "text-muted-foreground"
            : undefined,
        className
      )}
    >
      {children}
    </p>
  )
}
