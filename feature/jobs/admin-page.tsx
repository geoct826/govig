import { JobsPage } from "./jobs-page"
import { PermRead } from "@/lib/scopes"

export const path = "/govig/jobs"
export const label = "Jobs"
export const order = 30
export const scopeModel = "job"
export const scopeMin = PermRead
export const blurb = "Review background jobs and retry eligible failures."
export const Page = JobsPage
