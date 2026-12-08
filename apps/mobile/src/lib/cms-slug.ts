/** Roots the CMS must not claim (mirrors model.reservedSitePageRoots). */
export const reservedSitePageRoots = [
  "govig",
  "admin",
  "account",
  "graphql",
  "tasks",
  "assets",
] as const

export function normalizeSitePageSlug(slug: string) {
  return slug.trim().toLowerCase()
}

export function reservedSitePageSlug(slug: string) {
  const value = normalizeSitePageSlug(slug)
  if (value === "app" || value === "index" || value === "404") return true
  return reservedSitePageRoots.some(
    (root) => value === root || value.startsWith(`${root}-`)
  )
}

export function pathFromSlug(slug: string) {
  return slug === "home" ? "/" : `/${slug}`
}

export function slugFromPath(path: string) {
  const trimmed = path.trim()
  if (!trimmed || trimmed === "/") return "home"
  const body = trimmed.startsWith("/") ? trimmed.slice(1) : trimmed
  if (body.includes("/")) return ""
  return normalizeSitePageSlug(body)
}
