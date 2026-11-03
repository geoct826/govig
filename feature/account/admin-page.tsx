import { AccountsPage } from "./admin/accounts-page"
import { PermRead } from "@/lib/scopes"

export const path = "/persons"
export const label = "Accounts"
export const order = 0
export const scopeModel = "person"
export const scopeMin = PermRead
export const Page = AccountsPage
