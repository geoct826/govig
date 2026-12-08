import type { FormEvent } from "react"
import { useState } from "react"
import { useMutation, useQuery } from "urql"

import { AccountCard, AccountLinks, formValues } from "./account-form"
import {
  captureAdminUserId,
  peekAdminPerson,
  stashAdminPerson,
  type AdminPersonTarget,
} from "./admin-target"
import { accountCopy } from "./copy"
import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import {
  PermAdmin,
  scopeAllows,
  sessionScopesQuery,
} from "@/lib/scopes"
import { adminScopeCreate } from "../admin/operations"

// Keep in sync with feature.ScopeModels().
const scopeModels = ["person", "session", "scope", "device", "page", "job"] as const
const permLabels = ["None", "Read", "Write", "Admin"] as const

export function EditScopeForm({ onClose }: { onClose?: () => void }) {
  const adminUserId = useState(() =>
    captureAdminUserId(window.location.pathname)
  )[0]
  const stashed = adminUserId ? peekAdminPerson() : null
  const target =
    stashed && stashed.userId === adminUserId ? stashed : null
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const canScopeAdmin = scopeAllows(
    scopesResult.data?.session?.scopes,
    "scope",
    PermAdmin
  )

  if (!adminUserId || !target) {
    return (
      <AccountCard title={accountCopy.editScope.title} onClose={onClose}>
        <FormMessage tone="error">
          {accountCopy.profile.adminMissing}
        </FormMessage>
        <AccountLinks
          links={[{ href: "/govig/accounts", label: accountCopy.profile.accounts }]}
        />
      </AccountCard>
    )
  }

  if (scopesResult.fetching && !scopesResult.data) {
    return (
      <AccountCard
        title={accountCopy.editScope.title}
        description={target.email}
        onClose={onClose}
      >
        <FormMessage tone="muted">{accountCopy.contacting}</FormMessage>
      </AccountCard>
    )
  }

  if (!canScopeAdmin) {
    return (
      <AccountCard
        title={accountCopy.editScope.title}
        description={target.email}
        onClose={onClose}
      >
        <FormMessage tone="error">action not allowed</FormMessage>
      </AccountCard>
    )
  }

  return <ScopeEditor person={target} onClose={onClose} />
}

function ScopeEditor({
  person,
  onClose,
}: {
  person: AdminPersonTarget
  onClose?: () => void
}) {
  const [target, setTarget] = useState(person)
  const [result, create] = useMutation(adminScopeCreate)
  const summary =
    target.scopes.length === 0
      ? accountCopy.editScope.none
      : target.scopes
          .map((s) => `${s.model}:${permLabels[s.permission] ?? s.permission}`)
          .join(", ")

  return (
    <AccountCard
      title={accountCopy.editScope.title}
      description={target.email}
      onClose={onClose}
    >
      <p className="text-sm text-muted-foreground">{summary}</p>
      <form
        className="flex flex-col gap-2"
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          const value = formValues(event)
          const model = value("model")
          const permission = Number(value("permission"))
          void create({
            input: { userId: target.userId, model, permission },
          }).then((res) => {
            if (!res.data?.scopeCreate) return
            const next = {
              ...target,
              scopes: [
                ...target.scopes.filter((s) => s.model !== model),
                { model, permission },
              ],
            }
            setTarget(next)
            stashAdminPerson(next)
          })
        }}
      >
        <label className="flex flex-col gap-1 text-sm">
          <span className="font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
            Model
          </span>
          <select
            name="model"
            required
            className="h-8 rounded-sm border border-plan/40 bg-transparent px-2.5 text-sm"
            defaultValue="person"
          >
            {scopeModels.map((model) => (
              <option key={model} value={model}>
                {model}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm">
          <span className="font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
            Permission
          </span>
          <select
            name="permission"
            required
            className="h-8 rounded-sm border border-plan/40 bg-transparent px-2.5 text-sm"
            defaultValue={String(PermAdmin)}
          >
            {permLabels.map((label, value) => (
              <option key={label} value={value}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <Button type="submit" disabled={result.fetching}>
          {accountCopy.editScope.submit}
        </Button>
        {requestError(result.error) ? (
          <FormMessage tone="error">{requestError(result.error)}</FormMessage>
        ) : null}
        {result.data?.scopeCreate ? (
          <FormMessage>{accountCopy.saved}</FormMessage>
        ) : null}
      </form>
    </AccountCard>
  )
}
