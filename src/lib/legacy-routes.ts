export function canonicalPath(pathname: string) {
  if (pathname === "/account/sign-in") return "/govig/account/login"
  if (pathname === "/admin" || pathname.startsWith("/admin/")) {
    return "/govig" + pathname.slice("/admin".length)
  }
  if (pathname === "/account" || pathname.startsWith("/account/")) {
    return "/govig" + pathname
  }
  return pathname
}

export function replaceLegacyLocation() {
  const { pathname, search, hash } = window.location
  const canonical = canonicalPath(pathname)
  if (canonical !== pathname) {
    window.history.replaceState(window.history.state, "", canonical + search + hash)
  }
}

// Run before account modules read tokens from the URL fragment.
replaceLegacyLocation()
