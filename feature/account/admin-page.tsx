import { AccountsPage } from "./admin/accounts-page"
import { PermRead } from "@/lib/scopes"

export const path = "/govig/accounts"
export const label = "Accounts"
export const order = 10
export const scopeModel = "person"
export const scopeMin = PermRead
export const blurb = "Invite people, edit profiles, and grant scopes."
export const Page = AccountsPage
