const REFRESH_KEY = "govig_refresh_token"

let accessToken: string | null = null
let refreshToken: string | null = null

const listeners = new Set<() => void>()

const signOutChannel = new BroadcastChannel("govig-sign-out")

function notifySession() {
  listeners.forEach((listener) => listener())
}

function persistRefresh(token: string | null) {
  refreshToken = token
  try {
    if (token) sessionStorage.setItem(REFRESH_KEY, token)
    else sessionStorage.removeItem(REFRESH_KEY)
  } catch {
    // sessionStorage throws in some private-mode browsers.
  }
}

function dropLocal() {
  accessToken = null
  persistRefresh(null)
  notifySession()
}

// Other tabs only. This tab clears locally before postMessage.
signOutChannel.addEventListener("message", () => {
  dropLocal()
})

export function subscribeSession(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function setAccessToken(token: string | null) {
  accessToken = token || null
}

export function hydrateRefreshToken() {
  if (refreshToken) return refreshToken
  try {
    refreshToken = sessionStorage.getItem(REFRESH_KEY)
  } catch {
    refreshToken = null
  }
  return refreshToken
}

export function getRefreshToken() {
  return refreshToken
}

/** Store rotated tokens without notifying (refresh must not retrigger queries). */
export function replaceTokens(access: string, refresh: string) {
  accessToken = access
  persistRefresh(refresh)
}

export function openSession(access: string, refresh: string) {
  accessToken = access
  persistRefresh(refresh)
  notifySession()
}

export function openAccessSession(
  access: string | null | undefined,
  refresh: string | null | undefined
) {
  if (!access || !refresh) return false
  openSession(access, refresh)
  return true
}

export function refreshAccount() {
  notifySession()
}

export function getAccessToken() {
  return accessToken
}

/** Tell other same-origin tabs to drop their access token. Does not clear this tab. */
export function broadcastSignOut() {
  signOutChannel.postMessage("sign-out")
}

/** Clear this tab and broadcast so other tabs clear too. */
export function clearSession() {
  dropLocal()
  broadcastSignOut()
}

export function accessTokenExpired(token: string) {
  const payload = token.split(".")[1]
  if (!payload) {
    return true
  }
  try {
    const json = JSON.parse(
      atob(payload.replace(/-/g, "+").replace(/_/g, "/"))
    ) as { exp?: number }
    if (typeof json.exp !== "number") {
      return false
    }
    return json.exp * 1000 <= Date.now()
  } catch {
    return true
  }
}
