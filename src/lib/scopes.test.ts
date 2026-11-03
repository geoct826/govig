import { describe, expect, it } from "vitest"

import {
  PermAdmin,
  PermNone,
  PermRead,
  PermWrite,
  scopeAllows,
  scopeLevel,
} from "./scopes"

const scopes = [
  { model: "person", permission: PermRead },
  { model: "person", permission: PermWrite },
  { model: "session", permission: PermAdmin },
]

describe("scopeLevel", () => {
  it("returns the highest permission for a model", () => {
    expect(scopeLevel(scopes, "person")).toBe(PermWrite)
    expect(scopeLevel(scopes, "session")).toBe(PermAdmin)
  })

  it("returns none for a missing model or empty list", () => {
    expect(scopeLevel(scopes, "scope")).toBe(PermNone)
    expect(scopeLevel(null, "person")).toBe(PermNone)
    expect(scopeLevel(undefined, "person")).toBe(PermNone)
  })
})

describe("scopeAllows", () => {
  it("compares against the needed level", () => {
    expect(scopeAllows(scopes, "person", PermRead)).toBe(true)
    expect(scopeAllows(scopes, "person", PermAdmin)).toBe(false)
    expect(scopeAllows(scopes, "session", PermAdmin)).toBe(true)
  })
})
