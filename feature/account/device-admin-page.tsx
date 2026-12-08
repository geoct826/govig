import { DevicePage } from "./admin/device-page"
import { PermAdmin } from "@/lib/scopes"

export const path = "/govig/device"
export const label = "Devices"
export const order = 15
export const scopeModel = "device"
export const scopeMin = PermAdmin
export const blurb = "Temporarily raise device mint limits for office onboarding."
export const Page = DevicePage
