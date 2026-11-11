import { useQuery } from "urql"

import { FormMessage } from "@/components/ui/form-message"
import { useAdminTools } from "@/components/shell/admin-tools"
import { scopeAllows, sessionScopesQuery } from "@/lib/scopes"

export function AdminHubPage() {
  const tools = useAdminTools().filter((page) => !page.hub)
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const scopes = scopesResult.data?.session?.scopes
  const visible = tools.filter((page) =>
    scopeAllows(scopes, page.scopeModel, page.scopeMin)
  )

  if (scopesResult.fetching && !scopesResult.data) {
    return <FormMessage tone="muted">Contacting the API…</FormMessage>
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6">
      <header className="flex flex-col gap-2 border-b border-plan/30 pb-5">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Admin
        </h1>
        <p className="text-sm text-plan">Manage people and site content.</p>
        <p className="text-sm">
          <a
            href="/"
            className="text-plan underline-offset-4 hover:underline"
          >
            Back to public site
          </a>
        </p>
      </header>

      {visible.length === 0 ? (
        <FormMessage tone="muted">No admin tools for this account.</FormMessage>
      ) : (
        <ul className="divide-y divide-plan/25 border-y border-plan/35">
          {visible.map((page) => (
            <li key={page.path}>
              <a
                href={page.path}
                className="flex flex-col gap-1 px-1 py-4 hover:bg-plan/5"
              >
                <span className="font-heading text-lg font-semibold">
                  {page.label}
                </span>
                {page.blurb ? (
                  <span className="text-sm text-muted-foreground">
                    {page.blurb}
                  </span>
                ) : null}
              </a>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
