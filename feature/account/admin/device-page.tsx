import { useState } from "react"
import { useMutation, useQuery } from "urql"

import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { PermAdmin, scopeAllows, sessionScopesQuery } from "@/lib/scopes"

import {
  deviceMintLimitOverrideClear,
  deviceMintLimitOverrideSet,
  deviceMintLimitStatusQuery,
} from "./device-operations"

export function DevicePage() {
  const [limit, setLimit] = useState("100")
  const [scopesResult] = useQuery({ query: sessionScopesQuery })
  const canAdmin = scopeAllows(
    scopesResult.data?.session?.scopes,
    "device",
    PermAdmin
  )
  const [status, reload] = useQuery({
    query: deviceMintLimitStatusQuery,
    pause: !canAdmin,
  })
  const [, setOverride] = useMutation(deviceMintLimitOverrideSet)
  const [, clearOverride] = useMutation(deviceMintLimitOverrideClear)
  const [pending, setPending] = useState(false)
  const [message, setMessage] = useState("")
  const [error, setError] = useState("")

  const detail = status.data?.deviceMintLimitStatus

  async function onRaise() {
    const n = Number.parseInt(limit, 10)
    if (!Number.isFinite(n) || n < 1) {
      setError("Enter a limit of at least 1.")
      return
    }
    setPending(true)
    setError("")
    setMessage("")
    try {
      const result = await setOverride({ limit: n })
      if (result.error) {
        setError(requestError(result.error) || "Could not set override.")
        return
      }
      setMessage(
        `Override active at ${result.data?.deviceMintLimitOverrideSet.effectiveLimit} mints/IP for ${result.data?.deviceMintLimitOverrideSet.overrideTTLSeconds}s.`
      )
      reload({ requestPolicy: "network-only" })
    } finally {
      setPending(false)
    }
  }

  async function onClear() {
    setPending(true)
    setError("")
    setMessage("")
    try {
      const result = await clearOverride({})
      if (result.error) {
        setError(requestError(result.error) || "Could not clear override.")
        return
      }
      setMessage("Override cleared. Default mint limit restored.")
      reload({ requestPolicy: "network-only" })
    } finally {
      setPending(false)
    }
  }

  if (scopesResult.fetching && !scopesResult.data) {
    return <FormMessage tone="muted">Contacting the API…</FormMessage>
  }

  if (!canAdmin) {
    return (
      <FormMessage tone="error">
        Device admin scope is required to manage mint limits.
      </FormMessage>
    )
  }

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-6">
      <header className="flex flex-col gap-2 border-b border-plan/30 pb-5">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Devices
        </h1>
        <p className="text-sm text-plan">
          Temporary raise of the per-IP device mint limit for office onboarding.
          Override lives in memcache and expires automatically.
        </p>
      </header>

      {status.fetching && !detail ? (
        <FormMessage tone="muted">Loading limit status…</FormMessage>
      ) : status.error ? (
        <FormMessage tone="error">{requestError(status.error)}</FormMessage>
      ) : detail ? (
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
          <dt className="font-mono text-plan">Default</dt>
          <dd>{detail.defaultLimit} mints / IP / hour</dd>
          <dt className="font-mono text-plan">Effective</dt>
          <dd>{detail.effectiveLimit} mints / IP / hour</dd>
          <dt className="font-mono text-plan">Override</dt>
          <dd>
            {detail.overrideActive
              ? `Active (~${detail.overrideTTLSeconds}s TTL window on set)`
              : "None (using default)"}
          </dd>
        </dl>
      ) : null}

      <div className="flex flex-col gap-3 rounded-sm border border-plan/35 p-4">
        <label className="flex flex-col gap-1 text-sm">
          <span className="font-mono text-[10px] tracking-[0.12em] text-plan uppercase">
            Temporary limit
          </span>
          <input
            className="rounded-sm border border-plan/40 bg-vellum px-3 py-2"
            inputMode="numeric"
            value={limit}
            onChange={(event) => setLimit(event.target.value)}
            disabled={pending}
          />
        </label>
        <div className="flex flex-wrap gap-2">
          <Button type="button" disabled={pending} onClick={() => void onRaise()}>
            Raise for 4 hours
          </Button>
          <Button
            type="button"
            variant="outline"
            disabled={pending || !detail?.overrideActive}
            onClick={() => void onClear()}
          >
            Clear override
          </Button>
        </div>
      </div>

      {error ? <FormMessage tone="error">{error}</FormMessage> : null}
      {message ? <FormMessage tone="muted">{message}</FormMessage> : null}
    </div>
  )
}
