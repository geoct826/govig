import { afterEach, expect, test, vi } from "vitest"

import { accountEnabled } from "./account-enabled"

afterEach(() => {
  vi.unstubAllEnvs()
})

test("the Expo account flow stays on unless EXPO_PUBLIC_ACCOUNT is off", () => {
  vi.stubEnv("EXPO_PUBLIC_ACCOUNT", "")
  expect(accountEnabled()).toBe(true)
  vi.stubEnv("EXPO_PUBLIC_ACCOUNT", "on")
  expect(accountEnabled()).toBe(true)
  vi.stubEnv("EXPO_PUBLIC_ACCOUNT", " off ")
  expect(accountEnabled()).toBe(false)
})
