import { createContext, useContext, type ReactNode } from "react"

import type { AdminPage } from "@/domain-mounts"

const AdminToolsContext = createContext<AdminPage[]>([])

export function AdminToolsProvider({
  tools,
  children,
}: {
  tools: AdminPage[]
  children: ReactNode
}) {
  return (
    <AdminToolsContext.Provider value={tools}>
      {children}
    </AdminToolsContext.Provider>
  )
}

/** Tools for the /admin hub; shell owns the list so the hub never globs mounts. */
export function useAdminTools() {
  return useContext(AdminToolsContext)
}
