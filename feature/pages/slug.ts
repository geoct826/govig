/** Client helper mirroring model.SitePageSlugFromPath. */
export function slugFromPath(path: string) {
  const trimmed = path.trim()
  if (!trimmed || trimmed === "/") return "home"
  const body = trimmed.startsWith("/") ? trimmed.slice(1) : trimmed
  if (body.includes("/")) return ""
  return body.toLowerCase()
}

export function pathFromSlug(slug: string) {
  return slug === "home" ? "/" : `/${slug}`
}
