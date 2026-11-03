import { useEffect } from "react"
import { useQuery } from "urql"

import type { AdminPage, FeaturePage } from "@/domain-mounts"
import { requestError } from "@/lib/graphql-error"
import { navigate } from "@/lib/navigate"
import { scopeAllows, sessionScopesQuery } from "@/lib/scopes"
import { subscribeSession } from "@/lib/session"
import { sessionPerson } from "@/operations"
import { FormMessage } from "@/components/ui/form-message"
import { ShellFooter } from "./footer"

export function ShellPage({
  page,
  admin,
  pages,
  adminPages,
  path,
}: {
  page?: FeaturePage | AdminPage
  admin?: AdminPage
  pages: FeaturePage[]
  adminPages: AdminPage[]
  path: string
}) {
  const signedIn = Boolean(page && ("signedIn" in page ? page.signedIn : admin))
  const [result, reexecute] = useQuery({
    query: sessionPerson,
    pause: !signedIn,
  })
  const [scopesResult, reexecuteScopes] = useQuery({
    query: sessionScopesQuery,
    pause: !admin,
  })

  useEffect(() => {
    if (!signedIn) return
    return subscribeSession(() => {
      reexecute({ requestPolicy: "network-only" })
      if (admin) reexecuteScopes({ requestPolicy: "network-only" })
    })
  }, [signedIn, admin, reexecute, reexecuteScopes])

  useEffect(() => {
    if (!signedIn || !page || result.fetching || result.error) return
    if (result.data?.person) return
    navigate("/sign-in")
  }, [signedIn, page, result.fetching, result.error, result.data])

  let body
  if (!page) {
    body = <p>This page is not in the list.</p>
  } else if (signedIn && result.fetching) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (signedIn && result.error) {
    body = <FormMessage tone="error">{requestError(result.error)}</FormMessage>
  } else if (signedIn && !result.data?.person) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (
    admin &&
    !scopesResult.fetching &&
    !scopeAllows(
      scopesResult.data?.session?.scopes,
      admin.scopeModel,
      admin.scopeMin
    )
  ) {
    body = <FormMessage tone="error">action not allowed</FormMessage>
  } else if (admin && scopesResult.fetching && !scopesResult.data) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else {
    body = <page.Page />
  }

  return (
    <main className="min-h-0 min-w-0 flex-1 overflow-y-auto">
      <div className="flex min-h-full flex-col">
        <div className="flex-1 p-6 md:p-8">{body}</div>
        <ShellFooter pages={pages} adminPages={adminPages} path={path} />
      </div>
    </main>
  )
}
