import type { Metadata } from "expo-router/server"
import { print } from "graphql"

import type { SitePageQuery, SitePagesNavQuery } from "@/gql/graphql"
import { sitePageQuery, sitePagesNavQuery } from "@/operations"
import { pathFromSlug, reservedSitePageSlug } from "./cms-slug"

const origin = process.env.EXPO_PUBLIC_SITE_URL
let navRequest: Promise<SitePagesNavQuery> | undefined
const pageRequests = new Map<string, Promise<SitePageQuery["sitePage"]>>()

async function query<T>(document: string, variables?: Record<string, string>) {
  const response = await fetch(
    process.env.EXPO_PUBLIC_API_URL || "http://localhost:8080/graphql",
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ query: document, variables }),
      signal: AbortSignal.timeout(15_000),
    }
  )
  if (!response.ok)
    throw new Error(`CMS export failed (HTTP ${response.status}).`)
  const result = (await response.json()) as {
    data?: T
    errors?: { message: string }[]
  }
  if (!result.data || result.errors?.length) {
    throw new Error(
      result.errors?.[0]?.message || "CMS export returned no data."
    )
  }
  return result.data
}

export async function publicSlugs() {
  if (!origin) return []
  const { publishedSitePageSlugs } = await query<{
    publishedSitePageSlugs: string[]
  }>("query PublishedSitePageSlugs { publishedSitePageSlugs }")
  if (!publishedSitePageSlugs.includes("home")) {
    throw new Error(
      "Publish the CMS home page before building the Expo release."
    )
  }
  return publishedSitePageSlugs.filter((slug) => !reservedSitePageSlug(slug))
}

async function loadPage(slug: string) {
  if (!origin || !slug) return null
  let request = pageRequests.get(slug)
  if (!request) {
    request = query<SitePageQuery>(print(sitePageQuery), { slug }).then(
      ({ sitePage }) => sitePage
    )
    pageRequests.set(slug, request)
  }
  return (await request) ?? null
}

export async function loadCmsRoute(slug: string) {
  if (!origin || !slug) return { view: null, nav: [] }
  navRequest ??= query<SitePagesNavQuery>(print(sitePagesNavQuery))
  const [view, { sitePagesNav }] = await Promise.all([
    loadPage(slug),
    navRequest,
  ])
  if (slug === "home" && !view) {
    throw new Error("The CMS home page must be published for the web export.")
  }
  return {
    view,
    nav: sitePagesNav.filter(({ slug }) => !reservedSitePageSlug(slug)),
  }
}

export async function cmsMetadata(slug: string): Promise<Metadata> {
  const view = await loadPage(slug)
  if (!view || !origin) return { title: "Govig", robots: "noindex" }
  const { title: pageTitle, lead } = view.page
  const title = pageTitle === "Govig" ? pageTitle : `${pageTitle} | Govig`
  const description = lead.trim() || `Read ${pageTitle} on Govig.`
  const canonical = new URL(pathFromSlug(slug), origin).href
  const image = new URL("/govig-social.png", origin).href
  return {
    title,
    description,
    robots: process.env.GOVIG_WEB_INDEX === "1" ? "index,follow" : "noindex",
    alternates: { canonical },
    openGraph: {
      type: "website",
      siteName: "Govig",
      title,
      description,
      url: canonical,
      images: [{ url: image, width: 1200, height: 630, alt: "Govig" }],
    },
    twitter: {
      card: "summary_large_image",
      title,
      description,
      images: [image],
    },
  }
}
