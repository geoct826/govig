import type { AdminPage, FeaturePage } from "@/domain-mounts"

import { PageNav } from "./page-nav"

export function ShellFooter({
  pages,
  adminPages,
  path,
}: {
  pages: FeaturePage[]
  adminPages: AdminPage[]
  path: string
}) {
  return (
    <footer className="shrink-0 border-t border-plan/35">
      <div className="md:hidden">
        <PageNav
          pages={pages}
          adminPages={adminPages}
          path={path}
          variant="footer"
        />
      </div>
      <div className="flex items-start px-4 py-3">
        <span className="font-heading text-sm font-medium text-foreground">
          Govig
        </span>
      </div>
    </footer>
  )
}
