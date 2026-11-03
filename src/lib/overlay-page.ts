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

export function overlayReturnPath(pagePaths?: ReadonlySet<string>) {
  const stored = storedPage()
  if (stored && (!pagePaths || pagePaths.has(stored))) return stored
  return "/"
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
