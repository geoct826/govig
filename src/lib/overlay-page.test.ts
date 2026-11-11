import { afterEach, describe, expect, it } from "vitest"

import {
  clearOverlayPage,
  isAccountPath,
  isAdminPath,
  isInfrastructurePath,
  overlayReturnPath,
  rememberOverlayPage,
} from "./overlay-page"

afterEach(() => {
  clearOverlayPage()
})

describe("overlayReturnPath", () => {
  it("defaults to home when nothing is stored", () => {
    expect(overlayReturnPath()).toBe("/")
  })

  it("returns a remembered same-origin page path", () => {
    rememberOverlayPage("/building")
    expect(overlayReturnPath()).toBe("/building")
  })

  it("keeps an admin underlay (hybrid)", () => {
    rememberOverlayPage("/admin/accounts")
    expect(
      overlayReturnPath(new Set(["/", "/admin", "/admin/accounts", "/account"]))
    ).toBe("/admin/accounts")
  })

  it("keeps a public underlay (hybrid)", () => {
    rememberOverlayPage("/building")
    expect(
      overlayReturnPath(new Set(["/", "/building", "/admin", "/admin/accounts"]))
    ).toBe("/building")
  })

  it("ignores a stored path outside the registered page set", () => {
    rememberOverlayPage("/building")
    expect(overlayReturnPath(new Set(["/", "/account"]))).toBe("/")
  })

  it("rejects protocol-relative and non-path values", () => {
    sessionStorage.setItem("govig-overlay-page", "//evil.example")
    expect(overlayReturnPath()).toBe("/")
    sessionStorage.setItem("govig-overlay-page", "building")
    expect(overlayReturnPath()).toBe("/")
  })
})

describe("path helpers", () => {
  it("classifies admin, account, and infrastructure paths", () => {
    expect(isAdminPath("/admin")).toBe(true)
    expect(isAdminPath("/admin/accounts")).toBe(true)
    expect(isAdminPath("/account")).toBe(false)
    expect(isAccountPath("/account")).toBe(true)
    expect(isAccountPath("/account/sign-in")).toBe(true)
    expect(isAccountPath("/admin")).toBe(false)
    expect(isInfrastructurePath("/graphql")).toBe(true)
    expect(isInfrastructurePath("/tasks/register-email")).toBe(true)
    expect(isInfrastructurePath("/_local/bootstrap-admin")).toBe(true)
    expect(isInfrastructurePath("/get-started")).toBe(false)
  })
})
