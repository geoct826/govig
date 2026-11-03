import { afterEach, describe, expect, it } from "vitest"

import {
  clearOverlayPage,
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
