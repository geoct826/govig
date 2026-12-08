const storageKey = "govig-overlay-page"

function storedPage() {
  try {
    const value = sessionStorage.getItem(storageKey)
    if (value && value.startsWith("/") && !value.startsWith("//")) return value
  } catch {
    return ""
  }
  return ""
}

export function isAdminPath(path: string) {
  return path === "/govig" || path.startsWith("/govig/")
}

/** Reserved paths the CMS reader must not claim (shell resolve order). */
export function isInfrastructurePath(path: string) {
  return (
    path === "/graphql" ||
    path.startsWith("/tasks/") ||
    path.startsWith("/_local/") ||
    path.startsWith("/assets/")
  )
}

/**
 * Page under an open overlay, or the fallback when nothing valid is stored.
 */
export function overlayReturnPath(pagePaths?: ReadonlySet<string>, fallback = "/govig") {
  const stored = storedPage()
  if (stored && (!pagePaths || pagePaths.has(stored))) return stored
  return fallback
}

export function rememberOverlayPage(pagePath: string) {
  try {
    sessionStorage.setItem(storageKey, pagePath)
  } catch {
    // sessionStorage can be unavailable.
  }
}

export function clearOverlayPage() {
  try {
    sessionStorage.removeItem(storageKey)
  } catch {
    // sessionStorage can be unavailable.
  }
}
