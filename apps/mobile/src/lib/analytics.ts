type AnalyticsWindow = typeof window & {
  dataLayer?: unknown[]
  [key: `ga-disable-${string}`]: boolean
}

let clientID = ""
let initialized = false
let active = false
let previousLocation = ""

export function getAnalyticsClientID() {
  return active ? clientID : ""
}

export function startPageView(path: string, title: string) {
  const id = process.env.EXPO_PUBLIC_GA_MEASUREMENT_ID?.trim()
  if (typeof window === "undefined" || !id || !/^G-[A-Z0-9]+$/.test(id)) return

  const browser = window as AnalyticsWindow
  const location = new URL(path, window.location.origin).href
  browser[`ga-disable-${id}`] = false
  active = true

  const dataLayer = (browser.dataLayer ??= [])
  const gtag: (...args: unknown[]) => void = function () {
    // Keep the Google tag queue entry in the format used by its loader.
    // eslint-disable-next-line prefer-rest-params
    dataLayer.push(arguments)
  }

  if (!initialized) {
    initialized = true
    gtag("js", new Date())
    gtag("config", id, {
      send_page_view: false,
      page_location: location,
      page_referrer: "",
      allow_google_signals: false,
      allow_ad_personalization_signals: false,
    })
    gtag("get", id, "client_id", (value: unknown) => {
      if (typeof value === "string") clientID = value
    })
    const script = document.createElement("script")
    script.async = true
    script.src = `https://www.googletagmanager.com/gtag/js?id=${id}`
    document.head.append(script)
  }

  if (previousLocation !== location) {
    const referrer =
      previousLocation ||
      (document.referrer ? new URL(document.referrer).origin : "")
    gtag("set", {
      page_location: location,
      page_referrer: referrer,
      page_title: title,
    })
    gtag("event", "page_view", {
      page_location: location,
      page_referrer: referrer,
      page_title: title,
    })
    previousLocation = location
  }
  return () => {
    active = false
    browser[`ga-disable-${id}`] = true
  }
}
