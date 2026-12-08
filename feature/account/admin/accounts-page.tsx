import { useState } from "react"
import { useMutation, useQuery } from "urql"

import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import {
  PermAdmin,
  PermWrite,
  scopeAllows,
  sessionScopesQuery,
} from "@/lib/scopes"
import { formValues } from "../forms/account-form"
import { stashAdminPerson } from "../forms/admin-target"

import { adminPersonInvite, adminPersonsQuery } from "./operations"

const pageSize = 25
const permLabels = ["None", "Read", "Write", "Admin"] as const

type PersonRow = {
  email: string
  firstName: string
  lastName: string
  validated: boolean
  userId?: string | null
  scopes: { model: string; permission: number }[]
}

function displayName(person: PersonRow) {
  const name = [person.firstName, person.lastName]
    .map((part) => part.trim())
    .filter(Boolean)
    .join(" ")
  return name || person.email
}

function scopeSummary(scopes: PersonRow["scopes"]) {
  if (scopes.length === 0) return "—"
  return scopes
    .map((s) => `${s.model}:${permLabels[s.permission] ?? s.permission}`)
    .join(", ")
}

export function AccountsPage() {
  const [cursor, setCursor] = useState<string | null>(null)
  const [prior, setPrior] = useState<PersonRow[]>([])
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const scopes = scopesResult.data?.session?.scopes
  const canWrite = scopeAllows(scopes, "person", PermWrite)
  const canEdit =
    scopeAllows(scopes, "person", PermAdmin) ||
    scopeAllows(scopes, "scope", PermAdmin)

  const [result, reexecute] = useQuery({
    query: adminPersonsQuery,
    variables: { limit: pageSize, cursor: cursor ?? undefined },
  })

  const page = (result.data?.persons.items ?? []).map(normalizePerson)
  const items = cursor ? dedupeByEmail([...prior, ...page]) : page
  const nextCursor = result.data?.persons.nextCursor ?? ""

  function reload() {
    setCursor(null)
    setPrior([])
    reexecute({ requestPolicy: "network-only" })
  }

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-6">
      <header className="flex flex-col gap-2 border-b border-plan/30 pb-5">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Accounts
        </h1>
        <p className="text-sm text-plan">
          People with accounts or pending invites.
        </p>
      </header>

      {canWrite ? <InviteForm onDone={reload} /> : null}

      {result.fetching && items.length === 0 ? (
        <FormMessage tone="muted">Contacting the API…</FormMessage>
      ) : result.error ? (
        <FormMessage tone="error">{requestError(result.error)}</FormMessage>
      ) : items.length === 0 ? (
        <FormMessage tone="muted">No people.</FormMessage>
      ) : (
        <div className="overflow-x-auto rounded-sm border border-plan/35">
          <table className="w-full text-left text-sm">
            <thead className="bg-plan/10 font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
              <tr>
                <th className="px-3 py-2 font-medium">Name</th>
                <th className="px-3 py-2 font-medium">Email</th>
                <th className="px-3 py-2 font-medium">Status</th>
                <th className="px-3 py-2 font-medium">Scopes</th>
                {canEdit ? (
                  <th className="px-3 py-2 font-medium"> </th>
                ) : null}
              </tr>
            </thead>
            <tbody>
              {items.map((person) => (
                <tr key={person.email} className="border-t border-plan/25">
                  <td className="px-3 py-2 font-medium">
                    {displayName(person)}
                  </td>
                  <td className="px-3 py-2">{person.email}</td>
                  <td className="px-3 py-2 whitespace-nowrap">
                    {person.validated ? "Verified" : "Unverified"}
                  </td>
                  <td className="px-3 py-2 text-muted-foreground">
                    {scopeSummary(person.scopes)}
                  </td>
                  {canEdit ? (
                    <td className="px-3 py-2 text-right">
                      {person.userId ? (
                        <a
                          href={`/govig/account/profile#userId=${person.userId}`}
                          className="font-medium text-foreground underline decoration-plan/50 underline-offset-4 hover:decoration-plan"
                          onClick={() => {
                            stashAdminPerson({
                              email: person.email,
                              firstName: person.firstName,
                              lastName: person.lastName,
                              validated: person.validated,
                              userId: person.userId!,
                              scopes: person.scopes,
                            })
                          }}
                        >
                          Edit
                        </a>
                      ) : (
                        <span className="text-muted-foreground">—</span>
                      )}
                    </td>
                  ) : null}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {nextCursor ? (
        <Button
          type="button"
          variant="outline"
          disabled={result.fetching}
          onClick={() => {
            setPrior(items)
            setCursor(nextCursor)
          }}
        >
          Load more
        </Button>
      ) : null}
    </div>
  )
}

function normalizePerson(row: {
  email: string
  firstName: string
  lastName: string
  validated: boolean
  userId?: string | null
  scopes: ({ model: string; permission: number } | null)[]
}): PersonRow {
  return {
    email: row.email,
    firstName: row.firstName,
    lastName: row.lastName,
    validated: row.validated,
    userId: row.userId,
    scopes: row.scopes.filter(
      (s): s is { model: string; permission: number } => s != null
    ),
  }
}

function dedupeByEmail(rows: PersonRow[]): PersonRow[] {
  const seen = new Set<string>()
  const out: PersonRow[] = []
  for (const row of rows) {
    if (seen.has(row.email)) continue
    seen.add(row.email)
    out.push(row)
  }
  return out
}

function InviteForm({ onDone }: { onDone: () => void }) {
  const [result, invite] = useMutation(adminPersonInvite)
  return (
    <form
      className="flex flex-col gap-2 sm:flex-row sm:items-end"
      onSubmit={(event) => {
        const value = formValues(event)
        void invite({ input: { email: value("email") } }).then((res) => {
          if (res.data?.personInvite) onDone()
        })
      }}
    >
      <label className="flex min-w-0 flex-1 flex-col gap-1 text-sm">
        Invite email
        <input
          name="email"
          type="email"
          required
          autoComplete="email"
          className="h-8 rounded-sm border border-plan/40 bg-transparent px-2.5 text-sm outline-none focus-visible:border-plan focus-visible:ring-3 focus-visible:ring-plan/30"
        />
      </label>
      <Button type="submit" disabled={result.fetching}>
        Invite
      </Button>
      {requestError(result.error) ? (
        <FormMessage tone="error">{requestError(result.error)}</FormMessage>
      ) : null}
      {result.data?.personInvite ? (
        <FormMessage>Invite accepted.</FormMessage>
      ) : null}
    </form>
  )
}
