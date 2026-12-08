const storageKey = "govig-admin-person"

export type AdminPersonTarget = {
  email: string
  firstName: string
  lastName: string
  validated: boolean
  userId: string
  scopes: { model: string; permission: number }[]
}

export function stashAdminPerson(person: AdminPersonTarget) {
  try {
    sessionStorage.setItem(storageKey, JSON.stringify(person))
  } catch {
    // sessionStorage can be unavailable.
  }
}

export function peekAdminPerson(): AdminPersonTarget | null {
  try {
    const raw = sessionStorage.getItem(storageKey)
    if (!raw) return null
    const parsed = JSON.parse(raw) as AdminPersonTarget
    if (!parsed?.userId || !parsed?.email) return null
    return parsed
  } catch {
    return null
  }
}

export function clearAdminPerson() {
  try {
    sessionStorage.removeItem(storageKey)
  } catch {
    // sessionStorage can be unavailable.
  }
}

const adminOverlayPaths = new Set([
  "/govig/account/profile",
  "/govig/account/change-email",
  "/govig/account/edit-scope",
])

/** Read #userId= on admin edit overlays, keep stash, strip the hash. */
export function captureAdminUserId(pathname: string) {
  if (!adminOverlayPaths.has(pathname)) return ""
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""))
  const userId = params.get("userId") ?? ""
  if (window.location.hash) {
    window.history.replaceState(null, "", window.location.pathname)
  }
  return userId
}
