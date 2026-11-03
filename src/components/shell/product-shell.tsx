import { domainAdminPages, domainMounts, mountPages } from "@/domain-mounts"
import { installClientNavigation, usePathname } from "@/lib/navigate"
import { overlayReturnPath } from "@/lib/overlay-page"

import { ShellHeader } from "./header"
import { ShellPage } from "./page"
import { ShellSidebar } from "./sidebar"

const pages = Object.values(domainMounts)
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
const pagePaths = new Set([
  ...pages.map((page) => page.path),
  ...adminPages.map((page) => page.path),
])

installClientNavigation(overlayPaths, pagePaths)

export function ProductShell() {
  const here = usePathname()
  const path = overlayPaths.has(here) ? overlayReturnPath(pagePaths) : here
  const current =
    pages.find((page) => page.path === path) ??
    adminPages.find((page) => page.path === path)
  const admin = adminPages.find((page) => page.path === path)

  return (
    <div className="flex h-svh flex-col overflow-hidden">
      <ShellHeader />
      <div className="flex min-h-0 flex-1 overflow-hidden md:flex-row">
        <ShellSidebar pages={pages} adminPages={adminPages} path={path} />
        <ShellPage
          page={current}
          admin={admin}
          pages={pages}
          adminPages={adminPages}
          path={path}
        />
      </div>
    </div>
  )
}
