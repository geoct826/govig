import { afterEach, expect, it, vi } from "vitest"
import { canonicalPath } from "./legacy-routes"

afterEach(() => window.history.replaceState(null, "", "/"))

it.each([
  ["/admin", "/govig"],
  ["/admin/content", "/govig/content"],
  ["/account", "/govig/account"],
  ["/account/sign-in", "/govig/account/login"],
  ["/account/login", "/govig/account/login"],
  ["/accounting", "/accounting"],
])("maps %s to %s", (path, expected) => {
  expect(canonicalPath(path)).toBe(expected)
})

it("makes a legacy email token available to the account form on startup", async () => {
  vi.resetModules()
  window.history.replaceState(null, "", "/account/reset?source=email#token=abc.def")
  await import("./legacy-routes")
  const { linkToken } = await import("../../feature/account/forms/link-token")

  expect(linkToken).toBe("abc.def")
  expect(window.location.pathname + window.location.search).toBe("/govig/account/reset?source=email")
  expect(window.location.hash).toBe("")
})
