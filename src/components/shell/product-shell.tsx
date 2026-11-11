import { useMemo } from "react"
import { useQuery } from "urql"

import { domainAdminPages, domainMounts, mountPages, type FeaturePage } from "@/domain-mounts"
import { installClientNavigation, usePathname } from "@/lib/navigate"
import {
  isAccountPath,
  isAdminPath,
  isInfrastructurePath,
  overlayReturnPath,
} from "@/lib/overlay-page"
import { sitePagesNavQuery } from "../../../feature/pages/operations"
import { CmsPageReader } from "../../../feature/pages/reader"
import { pathFromSlug } from "../../../feature/pages/slug"

import { AdminToolsProvider } from "./admin-tools"
import { ShellHeader } from "./header"
import { ShellPage } from "./page"
import { ShellSidebar } from "./sidebar"

const mountPagesList = Object.values(domainMounts)
  .flatMap(mountPages)
  .sort((a, b) => a.order - b.order || a.path.localeCompare(b.path))

const adminPages = Object.values(domainAdminPages).sort(
  (a, b) => a.order - b.order || a.path.localeCompare(b.path)
)

const overlayPaths = new Set(
  Object.values(domainMounts).flatMap((mount) => [
    ...(mount.overlayPaths ?? []),
  ])
)

function installNav(pagePaths: ReadonlySet<string>) {
  installClientNavigation(overlayPaths, pagePaths)
}

export function ProductShell() {
  const here = usePathname()
  const [navResult] = useQuery({ query: sitePagesNavQuery })
  const cmsNav = navResult.data?.sitePagesNav ?? []

  const cmsFeaturePages: FeaturePage[] = useMemo(
    () =>
      cmsNav.map((page) => ({
        path: page.path || pathFromSlug(page.slug),
        label: page.title,
        order: page.sortOrder,
        Page: () => null,
      })),
    [cmsNav]
  )

  const pages = useMemo(() => {
    const byPath = new Map<string, FeaturePage>()
    for (const page of [...mountPagesList, ...cmsFeaturePages]) {
      if (!byPath.has(page.path)) byPath.set(page.path, page)
    }
    return [...byPath.values()].sort(
      (a, b) => a.order - b.order || a.path.localeCompare(b.path)
    )
  }, [cmsFeaturePages])

  const pagePaths = useMemo(
    () =>
      new Set([
        ...pages.map((page) => page.path),
        ...adminPages.map((page) => page.path),
      ]),
    [pages]
  )

  installNav(pagePaths)

  const path = overlayPaths.has(here) ? overlayReturnPath(pagePaths) : here
  const mounted =
    mountPagesList.find((page) => page.path === path) ??
    adminPages.find((page) => page.path === path)
  const admin = adminPages.find((page) => page.path === path)
  const cmsFallback =
    !mounted &&
    !isAdminPath(path) &&
    !isAccountPath(path) &&
    !isInfrastructurePath(path)
  const current = mounted ?? (cmsFallback ? pages.find((page) => page.path === path) : undefined)
  const bare = Boolean(
    current && "chrome" in current && current.chrome === "bare"
  )
  const shellPages = isAdminPath(path)
    ? []
    : pages.filter((page) => {
        const mount = mountPagesList.find((m) => m.path === page.path)
        if (mount) return mount.nav !== false
        return true
      })
  const shellAdminPages = adminPages

  const pageBody = cmsFallback ? (
    <CmsPageReader path={path} />
  ) : undefined

  if (bare) {
    return (
      <AdminToolsProvider tools={adminPages}>
        <div className="min-h-svh">
          <ShellPage
            page={current}
            admin={admin}
            pages={shellPages}
            adminPages={shellAdminPages}
            path={path}
            bare
            body={pageBody}
          />
        </div>
      </AdminToolsProvider>
    )
  }

  const adminArea = isAdminPath(path)

  return (
    <AdminToolsProvider tools={adminPages}>
      <div className="flex h-svh flex-col overflow-hidden">
        <ShellHeader adminArea={adminArea} />
        <div className="flex min-h-0 flex-1 overflow-hidden md:flex-row">
          <ShellSidebar
            pages={shellPages}
            adminPages={shellAdminPages}
            path={path}
          />
          <ShellPage
            page={current ?? (cmsFallback ? { path, label: path, order: 0, Page: () => null } : undefined)}
            admin={admin}
            pages={shellPages}
            adminPages={shellAdminPages}
            path={path}
            body={pageBody}
          />
        </div>
      </div>
    </AdminToolsProvider>
  )
}
