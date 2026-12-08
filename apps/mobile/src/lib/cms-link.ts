import type { Href } from "expo-router"

export function cmsLink(href: string): Href | undefined {
  const value = href.trim()
  if (
    !value ||
    value.includes("\\") ||
    [...value].some((char) => char < " ") ||
    value.startsWith("//")
  )
    return
  if (/^https?:\/\/[^/]/i.test(value) || /^mailto:[^?]+/i.test(value)) {
    return value as Href
  }
  if (/^(?:\/|\.{1,2}\/)/.test(value)) return value as Href
  if (!/^[#?]|^[^/?#]*:/.test(value)) return `./${value}` as Href
}
