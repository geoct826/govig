import { useEffect, useState } from "react"

import { isPublicPath } from "@/lib/analytics"
import {
  clearOverlayPage,
  overlayReturnPath,
  rememberOverlayPage,
} from "@/lib/overlay-page"

type NavigateOptions = { replace?: boolean }

const listeners = new Set<() => void>()
let installed = false
let overlayPaths: ReadonlySet<string> = new Set()
let pagePaths: ReadonlySet<string> = new Set()

export function getPathname() {
  return window.location.pathname
}

export function subscribePath(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function notify() {
  for (const listener of listeners) listener()
  const ga = String(import.meta.env.VITE_GA_MEASUREMENT_ID ?? "").trim()
  if (
    ga &&
    typeof window.gtag === "function" &&
    isPublicPath(window.location.pathname)
  ) {
    window.gtag("event", "page_view", {
      page_path: window.location.pathname + window.location.search,
    })
  }
}

/** Remember the page under an overlay open (link or navigate). */
function rememberOpeningOverlay(nextPathname: string) {
  if (
    overlayPaths.has(nextPathname) &&
    !overlayPaths.has(window.location.pathname) &&
    pagePaths.has(window.location.pathname)
  ) {
    rememberOverlayPage(window.location.pathname)
  }
}

/** Same-origin path change without a document reload. */
export function navigate(to: string, opts?: NavigateOptions) {
  const url = new URL(to, window.location.href)
  if (url.origin !== window.location.origin) {
    window.location.assign(url.href)
    return
  }
  const next = url.pathname + url.search + url.hash
  const current =
    window.location.pathname + window.location.search + window.location.hash
  if (next === current) return
  rememberOpeningOverlay(url.pathname)
  if (opts?.replace) window.history.replaceState(null, "", next)
  else window.history.pushState(null, "", next)
  notify()
  window.scrollTo(0, 0)
  document.querySelector("main")?.scrollTo(0, 0)
}

export function usePathname() {
  const [pathname, setPathname] = useState(getPathname)
  useEffect(() => subscribePath(() => setPathname(getPathname())), [])
  return pathname
}

/**
 * Intercept same-origin &lt;a&gt; clicks and back/forward so the shell
 * re-renders without a full reload. Remembers the page under an overlay.
 */
export function installClientNavigation(
  overlays: ReadonlySet<string>,
  pages: ReadonlySet<string>
) {
  if (typeof document === "undefined") return

  overlayPaths = overlays
  pagePaths = pages

  if (!overlayPaths.has(window.location.pathname)) clearOverlayPage()

  if (installed) return
  installed = true

  window.addEventListener("popstate", () => {
    notify()
  })

  document.addEventListener("click", (event) => {
    if (event.defaultPrevented || event.button !== 0) return
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
    const target = event.target
    if (!(target instanceof Element)) return
    const anchor = target.closest("a")
    if (!anchor || anchor.target === "_blank" || anchor.hasAttribute("download"))
      return
    const href = anchor.getAttribute("href")
    if (!href || href.startsWith("mailto:") || href.startsWith("tel:")) return
    const url = new URL(anchor.href, window.location.href)
    if (url.origin !== window.location.origin) return

    event.preventDefault()
    navigate(url.pathname + url.search + url.hash)
  })
}

function selfCheck() {
  if (typeof window === "undefined") return
  const before = listeners.size
  const stop = subscribePath(() => {})
  if (listeners.size !== before + 1) {
    throw new Error("navigate: subscribePath did not add a listener")
  }
  stop()
  if (listeners.size !== before) {
    throw new Error("navigate: unsubscribe did not remove a listener")
  }
  const prevOverlay = overlayPaths
  const prevPages = pagePaths
  overlayPaths = new Set(["/account/profile"])
  pagePaths = new Set(["/admin/accounts"])
  const here =
    window.location.pathname + window.location.search + window.location.hash
  window.history.replaceState(null, "", "/admin/accounts")
  rememberOpeningOverlay("/account/profile")
  const stored = overlayReturnPath()
  clearOverlayPage()
  window.history.replaceState(null, "", here)
  overlayPaths = prevOverlay
  pagePaths = prevPages
  if (stored !== "/admin/accounts") {
    throw new Error("navigate: rememberOpeningOverlay did not store the page")
  }
}

if (import.meta.env.DEV) selfCheck()
