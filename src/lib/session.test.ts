import { afterEach, describe, expect, it } from "vitest"

import {
  accessTokenExpired,
  clearSession,
  getAccessToken,
  getRefreshToken,
  hydrateRefreshToken,
  openAccessSession,
  openSession,
  replaceTokens,
  setAccessToken,
  subscribeSession,
} from "./session"

afterEach(() => {
  setAccessToken(null)
  clearSession()
})

function jwtWithExp(expSeconds: number) {
  const payload = btoa(JSON.stringify({ exp: expSeconds }))
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "")
  return `hdr.${payload}.sig`
}

describe("session access token", () => {
  it("opens and clears a session, notifying subscribers", () => {
    let n = 0
    const stop = subscribeSession(() => {
      n++
    })
    openSession("tok-1", "ref-1")
    expect(getAccessToken()).toBe("tok-1")
    expect(getRefreshToken()).toBe("ref-1")
    expect(sessionStorage.getItem("govig_refresh_token")).toBe("ref-1")
    expect(n).toBe(1)
    clearSession()
    expect(getAccessToken()).toBeNull()
    expect(getRefreshToken()).toBeNull()
    expect(sessionStorage.getItem("govig_refresh_token")).toBeNull()
    expect(n).toBe(2)
    stop()
  })

  it("stores a rotated refresh token without notifying", () => {
    let n = 0
    const stop = subscribeSession(() => {
      n++
    })
    openSession("tok-1", "ref-1")
    replaceTokens("tok-2", "ref-2")
    expect(getAccessToken()).toBe("tok-2")
    expect(sessionStorage.getItem("govig_refresh_token")).toBe("ref-2")
    expect(n).toBe(1)
    stop()
  })

  it("hydrates a refresh token left in this tab", () => {
    sessionStorage.setItem("govig_refresh_token", "ref-stored")
    expect(hydrateRefreshToken()).toBe("ref-stored")
    expect(getRefreshToken()).toBe("ref-stored")
  })

  it("openAccessSession rejects empty tokens", () => {
    expect(openAccessSession("", "ref")).toBe(false)
    expect(openAccessSession(null, null)).toBe(false)
    expect(openAccessSession("tok", "")).toBe(false)
    expect(openAccessSession("tok", "ref")).toBe(true)
    expect(getAccessToken()).toBe("tok")
    expect(getRefreshToken()).toBe("ref")
  })

  it("accessTokenExpired reads exp from the JWT payload", () => {
    expect(accessTokenExpired("not-a-jwt")).toBe(true)
    expect(accessTokenExpired(jwtWithExp(1))).toBe(true)
    expect(accessTokenExpired(jwtWithExp(Math.floor(Date.now() / 1000) + 3600))).toBe(
      false
    )
  })
})
