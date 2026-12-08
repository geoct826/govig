import { router } from "expo-router"
import { expect, test, vi } from "vitest"

import {
  closeAccountModal,
  finishAccountSignIn,
  openAccountModal,
  openProtectedSignIn,
} from "./account-nav"

vi.mock("expo-router", () => ({
  router: { push: vi.fn(), replace: vi.fn(), dismissTo: vi.fn() },
}))

test("account entry returns to its product page and direct links fall back to home", () => {
  openAccountModal(false, "/hosting")
  expect(router.push).toHaveBeenLastCalledWith("/account/sign-in")
  closeAccountModal()
  expect(router.dismissTo).toHaveBeenLastCalledWith("/hosting")

  closeAccountModal()
  expect(router.dismissTo).toHaveBeenLastCalledWith("/")

  openAccountModal(true, "/hosting")
  expect(router.push).toHaveBeenLastCalledWith("/account/profile")
  closeAccountModal()
})

test("a protected deep link is resumed only after sign-in", () => {
  const destination = "/app/account?tab=details#summary"
  openProtectedSignIn(destination)
  expect(router.replace).toHaveBeenLastCalledWith("/account/sign-in")
  finishAccountSignIn()
  expect(router.dismissTo).toHaveBeenLastCalledWith(destination)

  openProtectedSignIn(destination)
  closeAccountModal()
  expect(router.dismissTo).toHaveBeenLastCalledWith("/")
  finishAccountSignIn()
  expect(router.dismissTo).toHaveBeenLastCalledWith("/")
})
