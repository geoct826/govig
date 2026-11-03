import { graphql } from "@/gql"

/** Matches model.Perm* in Go. */
export const PermNone = 0
export const PermRead = 1
export const PermWrite = 2
export const PermAdmin = 3

export type ScopeRow = {
  model: string
  permission: number
}

export const sessionScopesQuery = graphql(`
  query SessionScopes {
    session {
      scopes {
        model
        permission
      }
    }
  }
`)

export function scopeLevel(
  scopes: readonly ScopeRow[] | null | undefined,
  model: string
): number {
  let best = PermNone
  for (const row of scopes ?? []) {
    if (row.model === model && row.permission > best) {
      best = row.permission
    }
  }
  return best
}

export function scopeAllows(
  scopes: readonly ScopeRow[] | null | undefined,
  model: string,
  need: number
): boolean {
  return scopeLevel(scopes, model) >= need
}
