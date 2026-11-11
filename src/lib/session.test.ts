import { afterEach, describe, expect, it } from "vitest"

import {
  accessTokenExpired,
  clearSession,
  getAccessToken,
  openAccessSession,
  openSession,
  setAccessToken,
  subscribeSession,
} from "./session"

afterEach(() => {
  setAccessToken(null)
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
    openSession("tok-1")
    expect(getAccessToken()).toBe("tok-1")
    expect(n).toBe(1)
    clearSession()
    expect(getAccessToken()).toBeNull()
    expect(n).toBe(2)
    stop()
  })

  it("openAccessSession rejects empty tokens", () => {
    expect(openAccessSession("")).toBe(false)
    expect(openAccessSession(null)).toBe(false)
    expect(openAccessSession("tok")).toBe(true)
    expect(getAccessToken()).toBe("tok")
  })

  it("accessTokenExpired reads exp from the JWT payload", () => {
    expect(accessTokenExpired("not-a-jwt")).toBe(true)
    expect(accessTokenExpired(jwtWithExp(1))).toBe(true)
    expect(accessTokenExpired(jwtWithExp(Math.floor(Date.now() / 1000) + 3600))).toBe(
      false
    )
  })
})
