import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"

import { clearOverlayPage, overlayReturnPath } from "./overlay-page"
import { getPathname, navigate, subscribePath } from "./navigate"

beforeAll(() => {
  window.scrollTo = () => {}
})

afterEach(() => {
  clearOverlayPage()
  window.history.replaceState(null, "", "/")
})

describe("navigate", () => {
  it("updates the path with pushState and notifies listeners", () => {
    const listener = vi.fn()
    const stop = subscribePath(listener)
    navigate("/get-started")
    expect(getPathname()).toBe("/get-started")
    expect(listener).toHaveBeenCalled()
    stop()
  })

  it("is a no-op when the URL is unchanged", () => {
    window.history.replaceState(null, "", "/hosting")
    const listener = vi.fn()
    const stop = subscribePath(listener)
    navigate("/hosting")
    expect(listener).not.toHaveBeenCalled()
    stop()
  })

  it("replace option uses replaceState", () => {
    window.history.replaceState(null, "", "/")
    navigate("/building")
    navigate("/operate", { replace: true })
    expect(getPathname()).toBe("/operate")
  })
})

describe("overlay memory via navigate module self-check paths", () => {
  it("overlayReturnPath still defaults without navigate install", () => {
    expect(overlayReturnPath()).toBe("/govig")
  })
})
