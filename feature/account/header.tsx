import { useEffect } from "react"
import { cn } from "cn"
import { useQuery } from "urql"

import { buttonVariants } from "@/components/ui/button"
import type { HeaderPlace } from "@/domain-mounts"
import { subscribeSession } from "@/lib/session"

import { accountCopy } from "./forms/copy"
import { personQuery } from "./forms/operations"

export const place: HeaderPlace = "right"
export const order = 0

export function Header() {
  const [result, reexecute] = useQuery({ query: personQuery })
  useEffect(
    () => subscribeSession(() => reexecute({ requestPolicy: "network-only" })),
    [reexecute]
  )
  const person = result.data?.person
  if (person) {
    const name = [person.firstName, person.lastName]
      .map((part) => part.trim())
      .filter(Boolean)
      .join(" ")
    return (
      <a
        href="/govig/account/profile"
        className={cn(
          buttonVariants({ variant: "outline" }),
          "max-w-48 truncate"
        )}
      >
        {name || person.email}
      </a>
    )
  }
  if (result.fetching) return null
  return (
    <>
      <a href="/govig/account/login" className={buttonVariants({ variant: "outline" })}>
        {accountCopy.links.signIn}
      </a>
      <a href="/govig/account/register" className={buttonVariants()}>
        {accountCopy.links.register}
      </a>
    </>
  )
}
