import { AdminHubPage } from "./admin-hub"
import { PermNone } from "@/lib/scopes"

export const path = "/govig"
export const label = "Admin"
export const order = 0
export const hub = true
export const scopeModel = "person"
export const scopeMin = PermNone
export const Page = AdminHubPage
