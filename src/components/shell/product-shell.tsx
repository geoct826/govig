import { useEffect, useMemo } from "react"

import { domainAdminPages, domainMounts, mountPages } from "@/domain-mounts"
import { installClientNavigation, navigate, usePathname } from "@/lib/navigate"
import { isAdminPath, overlayReturnPath } from "@/lib/overlay-page"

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

  const pages = useMemo(
    () =>
      [...mountPagesList].sort(
        (a, b) => a.order - b.order || a.path.localeCompare(b.path)
      ),
    []
  )

  const pagePaths = useMemo(
    () =>
      new Set([
        ...pages.map((page) => page.path),
        ...adminPages.map((page) => page.path),
      ]),
    [pages]
  )

  installNav(pagePaths)

  const path = overlayPaths.has(here)
    ? overlayReturnPath(pagePaths, "/govig/account")
    : here
  const mounted =
    mountPagesList.find((page) => page.path === path) ??
    adminPages.find((page) => page.path === path)
  const admin = adminPages.find((page) => page.path === path)

  useEffect(() => {
    if (mounted || isAdminPath(path)) return
    navigate("/govig", { replace: true })
  }, [mounted, path])

  const bare = Boolean(
    mounted && "chrome" in mounted && mounted.chrome === "bare"
  )
  const shellPages = isAdminPath(path)
    ? []
    : pages.filter((page) => {
        if (isAdminPath(page.path)) return false
        const mount = mountPagesList.find((m) => m.path === page.path)
        return mount ? mount.nav !== false : true
      })
  const shellAdminPages = adminPages
  const adminArea = isAdminPath(path)

  if (!mounted && !isAdminPath(path)) {
    return null
  }

  if (bare) {
    return (
      <AdminToolsProvider tools={adminPages}>
        <div className="min-h-svh">
          <ShellPage
            page={mounted}
            admin={admin}
            pages={shellPages}
            adminPages={shellAdminPages}
            path={path}
            bare
          />
        </div>
      </AdminToolsProvider>
    )
  }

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
            page={mounted}
            admin={admin}
            pages={shellPages}
            adminPages={shellAdminPages}
            path={path}
          />
        </div>
      </div>
    </AdminToolsProvider>
  )
}
