import { afterEach, describe, expect, it } from "vitest"

import {
  clearOverlayPage,
  isAdminPath,
  isInfrastructurePath,
  overlayReturnPath,
  rememberOverlayPage,
} from "./overlay-page"

afterEach(() => {
  clearOverlayPage()
})

describe("overlayReturnPath", () => {
  it("defaults to the admin hub when nothing is stored", () => {
    expect(overlayReturnPath()).toBe("/govig")
    expect(overlayReturnPath(undefined, "/govig/account")).toBe("/govig/account")
  })

  it("returns a remembered same-origin page path", () => {
    rememberOverlayPage("/govig/accounts")
    expect(overlayReturnPath()).toBe("/govig/accounts")
  })

  it("keeps an admin underlay", () => {
    rememberOverlayPage("/govig/accounts")
    expect(
      overlayReturnPath(new Set(["/govig", "/govig/accounts", "/govig/account"]))
    ).toBe("/govig/accounts")
  })

  it("ignores a stored path outside the registered page set", () => {
    rememberOverlayPage("/building")
    expect(overlayReturnPath(new Set(["/govig", "/govig/account"]))).toBe(
      "/govig"
    )
  })

  it("rejects protocol-relative and non-path values", () => {
    sessionStorage.setItem("govig-overlay-page", "//evil.example")
    expect(overlayReturnPath()).toBe("/govig")
    sessionStorage.setItem("govig-overlay-page", "building")
    expect(overlayReturnPath()).toBe("/govig")
  })
})

describe("path helpers", () => {
  it("classifies admin and infrastructure paths", () => {
    expect(isAdminPath("/govig")).toBe(true)
    expect(isAdminPath("/govig/accounts")).toBe(true)
    expect(isAdminPath("/govig/account")).toBe(true)
    expect(isAdminPath("/govig/account/login")).toBe(true)
    expect(isAdminPath("/govig-tools")).toBe(false)
    expect(isInfrastructurePath("/graphql")).toBe(true)
    expect(isInfrastructurePath("/tasks/register-email")).toBe(true)
    expect(isInfrastructurePath("/_local/bootstrap-admin")).toBe(true)
    expect(isInfrastructurePath("/get-started")).toBe(false)
  })
})
