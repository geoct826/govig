import { useEffect, type ReactNode } from "react"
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
  bare = false,
  body: bodyOverride,
}: {
  page?: FeaturePage | AdminPage
  admin?: AdminPage
  pages: FeaturePage[]
  adminPages: AdminPage[]
  path: string
  bare?: boolean
  body?: ReactNode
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
    navigate("/govig/account/login")
  }, [signedIn, page, result.fetching, result.error, result.data])

  const scopes = scopesResult.data?.session?.scopes
  const scopesLoading =
    Boolean(admin) &&
    (scopesResult.fetching ||
      scopesResult.stale ||
      (!scopesResult.data && !scopesResult.error))
  const anyToolAllowed = adminPages.some(
    (tool) => !tool.hub && scopeAllows(scopes, tool.scopeModel, tool.scopeMin)
  )
  const adminAllowed = admin
    ? admin.hub
      ? anyToolAllowed
      : scopeAllows(scopes, admin.scopeModel, admin.scopeMin)
    : true
  // Signed-in person who may use other tools lands on the hub instead of an error.
  const sendToHub =
    Boolean(admin) &&
    !admin?.hub &&
    !scopesLoading &&
    !adminAllowed &&
    anyToolAllowed

  useEffect(() => {
    if (sendToHub) navigate("/govig", { replace: true })
  }, [sendToHub])

  let body
  if (bodyOverride) {
    body = bodyOverride
  } else if (!page) {
    body = <p>This page is not in the list.</p>
  } else if (signedIn && result.fetching) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (signedIn && result.error) {
    body = <FormMessage tone="error">{requestError(result.error)}</FormMessage>
  } else if (signedIn && !result.data?.person) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (admin && scopesLoading) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (admin && sendToHub) {
    body = <FormMessage tone="muted">Contacting the API…</FormMessage>
  } else if (admin && !adminAllowed) {
    body = <FormMessage tone="error">action not allowed</FormMessage>
  } else {
    body = <page.Page />
  }

  if (bare) {
    return <main className="min-h-svh w-full">{body}</main>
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
