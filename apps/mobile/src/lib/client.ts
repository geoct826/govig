import { authExchange } from "@urql/exchange-auth"
import {
  cacheExchange,
  createClient,
  fetchExchange,
  getOperationName,
  mapExchange,
  stringifyDocument,
} from "urql"

import { getAnalyticsClientID } from "./analytics"
import { deviceIdHeader, ensureDeviceId, getStoredDeviceId } from "./device"
import {
  accessTokenExpired,
  clearSession,
  getAccessToken,
  getRefreshToken,
  getSessionGeneration,
  hydrateRefreshToken,
  isInvalidTokenError,
  replaceTokens,
} from "./session"
import { sessionRefreshMutation } from "../operations"
import type { SessionRefreshMutation } from "../gql/graphql"

export function graphqlURL() {
  return (
    process.env.EXPO_PUBLIC_API_URL || "http://localhost:8080/graphql"
  ).replace(/\/$/, "")
}

const refreshQuery = stringifyDocument(sessionRefreshMutation)
const publicOperations = new Set([
  "SitePage",
  "SitePagesNav",
  "DeviceRegister",
  "SessionCodeRequest",
  "SessionCodeVerify",
  "SignupTokenStatus",
  "PersonCodeComplete",
  "SessionDelete",
])
let refreshing: { token: string; promise: Promise<boolean> } | undefined

export function warmAccessToken(): Promise<boolean> {
  return refreshAccessToken(false)
}

async function refreshAccessToken(force: boolean): Promise<boolean> {
  await hydrateRefreshToken()
  const stored = getRefreshToken()
  if (refreshing && refreshing.token === stored) return refreshing.promise
  const access = getAccessToken()
  if (!force && access && !accessTokenExpired(access)) return true
  if (!stored) return false

  const generation = getSessionGeneration()
  const promise = (async () => {
    const deviceId = await getStoredDeviceId()
    const response = await fetch(graphqlURL(), {
      method: "POST",
      credentials: "omit",
      headers: {
        "Content-Type": "application/json",
        ...deviceIdHeader(deviceId),
      },
      body: JSON.stringify({
        operationName: "SessionRefresh",
        query: refreshQuery,
        variables: { refreshToken: stored },
      }),
    })
    if (!response.ok) throw new Error("Could not refresh the session.")
    const result = (await response.json()) as {
      data?: SessionRefreshMutation
      errors?: { message: string; extensions?: Record<string, unknown> }[]
    }
    if (generation !== getSessionGeneration() || stored !== getRefreshToken()) {
      return Boolean(getAccessToken())
    }
    const detail = result.data?.sessionRefresh
    if (
      isInvalidTokenError({ graphQLErrors: result.errors }) ||
      (!result.errors?.length &&
        detail?.accessToken === "" &&
        detail.refreshToken === "")
    ) {
      await clearSession()
      return false
    }
    if (result.errors?.length || !detail?.accessToken || !detail.refreshToken) {
      throw new Error("Could not refresh the session.")
    }
    await replaceTokens(detail.accessToken, detail.refreshToken)
    return true
  })()
  refreshing = { token: stored, promise }
  try {
    return await promise
  } finally {
    if (refreshing?.promise === promise) refreshing = undefined
  }
}

function withOtpDevice(fetchRequest: typeof fetch): typeof fetch {
  return async (input, init) => {
    const send = (id: string) => {
      const headers = new Headers(init?.headers)
      for (const [name, value] of Object.entries(deviceIdHeader(id))) {
        headers.set(name, value)
      }
      return fetchRequest(input, { ...init, headers })
    }
    const id = await ensureDeviceId()
    const response = await send(id)
    if (response.ok) {
      const result = (await response
        .clone()
        .json()
        .catch(() => null)) as {
        errors?: { extensions?: { code?: string } }[]
      } | null
      if (
        result?.errors?.some(
          ({ extensions }) => extensions?.code === "auth.device_unknown"
        )
      ) {
        return send(await ensureDeviceId(id))
      }
    }
    return response
  }
}

export function createProductClient() {
  return createClient({
    url: graphqlURL(),
    preferGetMethod: false,
    // Do not send the Vite admin HttpOnly refresh cookie from Expo web.
    fetchOptions: { credentials: "omit" },
    exchanges: [
      cacheExchange,
      mapExchange({
        async onOperation(operation) {
          if (getOperationName(operation.query) === "SessionCodeRequest") {
            return {
              ...operation,
              context: {
                ...operation.context,
                fetch: withOtpDevice(operation.context.fetch || fetch),
              },
            }
          }
          const id = await getStoredDeviceId()
          if (!id) return operation
          const fetchOptions =
            typeof operation.context.fetchOptions === "function"
              ? operation.context.fetchOptions()
              : operation.context.fetchOptions || {}
          return {
            ...operation,
            context: {
              ...operation.context,
              fetchOptions: {
                ...fetchOptions,
                headers: {
                  ...(fetchOptions.headers || {}),
                  ...deviceIdHeader(id),
                },
              },
            },
          }
        },
      }),
      authExchange(async (utils) => {
        await hydrateRefreshToken().catch(() => null)

        return {
          addAuthToOperation(operation) {
            const name = getOperationName(operation.query)
            if (name === "SitePage" || name === "SitePagesNav") {
              const clientID = getAnalyticsClientID()
              return clientID
                ? utils.appendHeaders(operation, { "X-GA-Client-Id": clientID })
                : operation
            }
            const token = getAccessToken()
            if (!token || publicOperations.has(name ?? "")) {
              return operation
            }
            return utils.appendHeaders(operation, {
              Authorization: `Bearer ${token}`,
            })
          },
          willAuthError(operation) {
            if (publicOperations.has(getOperationName(operation.query) ?? ""))
              return false
            const token = getAccessToken()
            return Boolean(
              getRefreshToken() && (!token || accessTokenExpired(token))
            )
          },
          didAuthError(error, operation) {
            if (publicOperations.has(getOperationName(operation.query) ?? ""))
              return false
            const response = error.response as Response | undefined
            return Boolean(
              getRefreshToken() &&
              (response?.status === 401 || isInvalidTokenError(error))
            )
          },
          async refreshAuth() {
            await refreshAccessToken(true)
          },
        }
      }),
      fetchExchange,
    ],
  })
}
