import { authExchange } from "@urql/exchange-auth"
import {
  cacheExchange,
  createClient,
  fetchExchange,
  getOperationName,
} from "urql"

import {
  accessTokenExpired,
  clearSession,
  getAccessToken,
  getRefreshToken,
  hydrateRefreshToken,
  replaceTokens,
} from "@/lib/session"
import { sessionRefresh } from "@/operations"

const refreshRetryPauseMs = 5000

export const client = createClient({
  url: "/graphql",
  preferGetMethod: false,
  fetchOptions: { credentials: "same-origin" },
  exchanges: [
    cacheExchange,
    authExchange(async (utils) => {
      let restored = false
      let refreshBlockedUntil = 0
      // Refresh rotates the cookie and the body token. A second parallel refresh
      // is stale and would clearSession. Coalesce so Person + SessionScopes share one call.
      let refreshInflight: Promise<void> | null = null

      async function refreshSession() {
        hydrateRefreshToken()
        restored = true
        if (refreshInflight) {
          await refreshInflight
          return
        }
        if (Date.now() < refreshBlockedUntil) return
        refreshInflight = (async () => {
          try {
            const result = await utils.mutate(sessionRefresh, {
              refreshToken: getRefreshToken(),
            })
            const next = result.data?.sessionRefresh
            if (next?.accessToken && next.refreshToken) {
              replaceTokens(next.accessToken, next.refreshToken)
              refreshBlockedUntil = 0
              return
            }
            // Soft reject (missing/expired/invalid refresh): empty tokens, no GraphQL error.
            // Datastore errors keep the access token so a later request can retry.
            if (result.error) {
              refreshBlockedUntil = Date.now() + refreshRetryPauseMs
              return
            }
            if (getAccessToken() || getRefreshToken()) {
              clearSession()
            }
          } catch {
            refreshBlockedUntil = Date.now() + refreshRetryPauseMs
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
