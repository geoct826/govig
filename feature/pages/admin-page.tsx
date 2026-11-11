import { ContentAdminPage } from "./admin/content-hub"
import { PermWrite } from "@/lib/scopes"

export const path = "/admin/content"
export const label = "Content"
export const order = 20
export const scopeModel = "page"
export const scopeMin = PermWrite
export const blurb = "Edit CMS pages and blocks for the public site."
export const Page = ContentAdminPage
