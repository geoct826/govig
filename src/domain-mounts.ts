import type { ReactNode } from "react"

export type FeaturePage = {
  path: string
  label: string
  order: number
  Page: () => ReactNode
  /** Anonymous viewers are sent to /govig/account/login. */
  signedIn?: boolean
  /** Non-link sidebar group label. Pages that share a section stay together. */
  section?: string
  /** Omit chrome (header, sidebar, padded footer). Default shell. */
  chrome?: "shell" | "bare"
  /** Include in the public sidebar/footer rail. Default true. */
  nav?: boolean
}

export type DomainMount = {
  /** One product page. Prefer `pages` when a domain registers more than one. */
  page?: FeaturePage
  pages?: FeaturePage[]
  Dialog?: () => ReactNode
  overlayPaths?: ReadonlySet<string>
}

export function mountPages(mount: DomainMount): FeaturePage[] {
  return [...(mount.pages ?? []), ...(mount.page ? [mount.page] : [])]
}

export const domainMounts = import.meta.glob<DomainMount>(
  "../feature/*/mount.tsx",
  { eager: true }
)

/** Admin screens: shown under sidebar Admin when the caller meets scopeMin. */
export type AdminPage = {
  path: string
  label: string
  order: number
  Page: () => ReactNode
  scopeModel: string
  scopeMin: number
  /** Hub lists tools; scope on the hub itself is unused. */
  hub?: boolean
  /** Short description on the hub card. */
  blurb?: string
}

export const domainAdminPages = import.meta.glob<AdminPage>(
  ["../feature/*/admin-page.tsx", "../feature/*/*-admin-page.tsx"],
  { eager: true }
)

export type HeaderPlace = "middle" | "right"

export type DomainHeader = {
  Header: () => ReactNode
  place: HeaderPlace
  order: number
}

export const domainHeaders = import.meta.glob<DomainHeader>(
  "../feature/*/header.tsx",
  { eager: true }
)
