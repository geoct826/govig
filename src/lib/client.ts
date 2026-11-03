import { authExchange } from "@urql/exchange-auth"
import {
  cacheExchange,
  createClient,
  fetchExchange,
  getOperationName,
} from "urql"

import { getGAClientId } from "@/lib/analytics"
import {
  accessTokenExpired,
  clearSession,
  getAccessToken,
  setAccessToken,
} from "@/lib/session"
import { sessionRefresh } from "@/operations"

export const client = createClient({
  url: "/graphql",
  preferGetMethod: false,
  fetchOptions: () => {
    const headers: Record<string, string> = {}
    const gaClientId = getGAClientId()
    if (gaClientId) {
      headers["X-GA-Client-Id"] = gaClientId
    }
    return { credentials: "same-origin" as const, headers }
  },
  exchanges: [
    cacheExchange,
    authExchange(async (utils) => {
      let restored = false
      // Refresh rotates the cookie; a second parallel refresh is stale and
      // would clearSession. Coalesce so Person + SessionScopes share one call.
      let refreshInflight: Promise<void> | null = null

      async function refreshSession() {
        restored = true
        if (refreshInflight) {
          await refreshInflight
          return
        }
        refreshInflight = (async () => {
          try {
            const headers: Record<string, string> = {}
            const gaClientId = getGAClientId()
            if (gaClientId) {
              headers["X-GA-Client-Id"] = gaClientId
            }
            const result = await utils.mutate(
              sessionRefresh,
              {},
              {
                fetchOptions: {
                  credentials: "same-origin",
                  headers,
                },
              }
            )
            const nextAccessToken = result.data?.sessionRefresh?.accessToken
            if (nextAccessToken) {
              setAccessToken(nextAccessToken)
              return
            }
            // Soft reject (missing/expired/invalid refresh): empty token, no GraphQL error.
            // Datastore errors keep the access token so a later request can retry.
            if (result.error) {
              return
            }
            if (getAccessToken()) {
              clearSession()
            }
          } catch {
            if (getAccessToken()) {
              clearSession()
            }
          }
        })()
        try {
          await refreshInflight
        } finally {
          refreshInflight = null
        }
      }

      return {
        addAuthToOperation(operation) {
          if (getOperationName(operation.query) === "SessionRefresh") {
            return operation
          }
          const token = getAccessToken()
          if (!token) {
            return operation
          }
          return utils.appendHeaders(operation, {
            Authorization: `Bearer ${token}`,
          })
        },
        willAuthError() {
          const token = getAccessToken()
          if (token) {
            return accessTokenExpired(token)
          }
          return !restored
        },
        didAuthError(error, operation) {
          if (getOperationName(operation.query) === "SessionRefresh") {
            return false
          }
          const response = error.response as Response | undefined
          if (response?.status === 401) {
            return true
          }
          // Memcache miss and other bearer rejects return GraphQL "invalid token" with HTTP 200.
          if (!getAccessToken()) {
            return false
          }
          return error.graphQLErrors.some(
            (graphQLError) => graphQLError.message === "invalid token"
          )
        },
        refreshAuth: refreshSession,
      }
    }),
    fetchExchange,
  ],
})
