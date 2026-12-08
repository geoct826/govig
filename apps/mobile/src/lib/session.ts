import * as SecureStore from "expo-secure-store"
import { Platform } from "react-native"

const REFRESH_KEY = "govig_refresh_token"

let accessToken: string | null = null
let refreshToken: string | null = null
let sessionGeneration = 0
let hydration: Promise<string | null> | undefined
const listeners = new Set<() => void>()

function notify() {
  listeners.forEach((listener) => listener())
}

/** Bumps when the signed-in identity changes so Person queries cannot reuse another user's cache. */
export function getSessionGeneration() {
  return sessionGeneration
}

async function persistRefresh(token: string | null) {
  refreshToken = token
  if (Platform.OS === "web") {
    if (typeof localStorage !== "undefined") {
      if (token) localStorage.setItem(REFRESH_KEY, token)
      else localStorage.removeItem(REFRESH_KEY)
    }
    return
  }
  if (token) await SecureStore.setItemAsync(REFRESH_KEY, token)
  else await SecureStore.deleteItemAsync(REFRESH_KEY)
}

export async function hydrateRefreshToken() {
  if (refreshToken) return refreshToken
  if (Platform.OS === "web") {
    refreshToken =
      typeof localStorage !== "undefined"
        ? localStorage.getItem(REFRESH_KEY)
        : null
    return refreshToken
  }
  const generation = sessionGeneration
  hydration ??= SecureStore.getItemAsync(REFRESH_KEY)
    .then((stored) => {
      if (generation === sessionGeneration && !refreshToken)
        refreshToken = stored
      return refreshToken
    })
    .finally(() => {
      hydration = undefined
    })
  return hydration
}

export function subscribeSession(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function getAccessToken() {
  return accessToken
}

export function getRefreshToken() {
  return refreshToken
}

export function setAccessToken(token: string | null) {
  accessToken = token || null
}

/** Store rotated tokens without notifying (refresh must not retrigger queries). */
export async function replaceTokens(access: string, refresh: string) {
  accessToken = access
  await persistRefresh(refresh)
}

export async function openSession(access: string, refresh: string) {
  sessionGeneration++
  accessToken = access
  await persistRefresh(refresh)
  notify()
}

export async function clearSession() {
  sessionGeneration++
  accessToken = null
  await persistRefresh(null)
  notify()
}

function decodeJwtPayload(token: string): { exp?: number } | null {
  const payload = token.split(".")[1]
  if (!payload) return null
  try {
    const b64 = payload.replace(/-/g, "+").replace(/_/g, "/")
    const padded = b64 + "=".repeat((4 - (b64.length % 4)) % 4)
    return JSON.parse(atob(padded)) as { exp?: number }
  } catch {
    return null
  }
}

export function accessTokenExpired(token: string) {
  const json = decodeJwtPayload(token)
  if (!json) return true
  if (typeof json.exp !== "number") return false
  return json.exp * 1000 <= Date.now()
}

/** True when the API rejected the request as an invalid or missing session. */
export function isInvalidTokenError(
  error?: {
    graphQLErrors?: readonly {
      message: string
      extensions?: Record<string, unknown>
    }[]
  } | null
) {
  if (!error?.graphQLErrors) return false
  return error.graphQLErrors.some(
    (graphQLError) =>
      graphQLError.message === "invalid token" ||
      graphQLError.extensions?.code === "auth.invalid"
  )
}
