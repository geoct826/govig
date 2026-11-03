import { domainAdminPages, domainMounts, mountPages } from "@/domain-mounts"

declare global {
  interface Window {
    dataLayer: unknown[]
    gtag: (...args: unknown[]) => void
  }
}

let clientId = ""

export function getGAClientId(): string {
  return clientId
}

/** Signed-in product pages and admin pages skip GA; overlays and other URLs are public. */
export function isPublicPath(pathname: string): boolean {
  for (const mount of Object.values(domainMounts)) {
    for (const page of mountPages(mount)) {
      if (page.path === pathname && page.signedIn) {
        return false
      }
    }
  }
  for (const page of Object.values(domainAdminPages)) {
    if (page.path === pathname) {
      return false
    }
  }
  return true
}

/** Parse `event:label,event:label`. Bad pairs are skipped. */
export function parseAdsConversions(raw: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const part of raw.split(",")) {
    const trimmed = part.trim()
    if (!trimmed) continue
    const i = trimmed.indexOf(":")
    if (i <= 0) continue
    const event = trimmed.slice(0, i).trim()
    const label = trimmed.slice(i + 1).trim()
    if (event && label) {
      out[event] = label
    }
  }
  return out
}

function measurementId(): string {
  return String(import.meta.env.VITE_GA_MEASUREMENT_ID ?? "").trim()
}

function adsId(): string {
  return String(import.meta.env.VITE_GOOGLE_ADS_ID ?? "").trim()
}

function adsConversions(): Record<string, string> {
  return parseAdsConversions(
    String(import.meta.env.VITE_GOOGLE_ADS_CONVERSIONS ?? ""),
  )
}

export function initAnalytics(): void {
  const ga = measurementId()
  const ads = adsId()
  if ((!ga && !ads) || !isPublicPath(window.location.pathname)) {
    return
  }

  window.dataLayer = window.dataLayer || []
  window.gtag = function gtag(...args: unknown[]) {
    window.dataLayer.push(args)
  }
  window.gtag("js", new Date())
  if (ga) {
    window.gtag("config", ga, { send_page_view: true })
    window.gtag("get", ga, "client_id", (value: string) => {
      if (typeof value === "string" && value) {
        clientId = value
      }
    })
  }
  if (ads) {
    window.gtag("config", ads)
  }

  const script = document.createElement("script")
  script.async = true
  script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(ga || ads)}`
  document.head.appendChild(script)
}

/** GA4 event when measurement id is set; Ads conversion when name is in the map. */
export function trackEvent(
  name: string,
  params?: Record<string, unknown>,
): void {
  if (!name || typeof window.gtag !== "function") {
    return
  }
  const ga = measurementId()
  if (ga) {
    window.gtag("event", name, params)
  }
  const ads = adsId()
  const label = adsConversions()[name]
  if (ads && label) {
    window.gtag("event", "conversion", {
      ...params,
      send_to: `${ads}/${label}`,
    })
  }
}
