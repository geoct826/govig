let accessToken: string | null = null

const listeners = new Set<() => void>()

const signOutChannel = new BroadcastChannel("govig-sign-out")

function notifySession() {
  listeners.forEach((listener) => listener())
}

function dropAccessToken() {
  accessToken = null
  notifySession()
}

// Other tabs only. This tab clears locally before postMessage.
signOutChannel.addEventListener("message", () => {
  dropAccessToken()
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

export function openSession(token: string) {
  accessToken = token
  notifySession()
}

export function openAccessSession(token: string | null | undefined) {
  if (!token) return false
  openSession(token)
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
  dropAccessToken()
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
