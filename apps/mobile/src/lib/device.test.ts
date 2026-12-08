import { afterEach, expect, test, vi } from "vitest"

vi.mock("expo-secure-store", () => ({}))
vi.mock("react-native", () => ({ Platform: { OS: "web" } }))

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
  vi.resetModules()
})

test("failed registration can retry and save the new device ID", async () => {
  const id = "a".repeat(32)
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(new Response(null, { status: 503 }))
    .mockResolvedValueOnce(Response.json({ data: { deviceRegister: { id } } }))
  vi.stubGlobal("fetch", fetch)
  const { ensureDeviceId, getStoredDeviceId } = await import("./device")

  await expect(getStoredDeviceId()).resolves.toBe("")
  expect(fetch).not.toHaveBeenCalled()
  await expect(ensureDeviceId()).rejects.toThrow("Could not register")
  await expect(
    Promise.all([ensureDeviceId(), ensureDeviceId()])
  ).resolves.toEqual([id, id])
  expect(fetch).toHaveBeenCalledTimes(2)
  expect(localStorage.getItem("govig_device_id")).toBe(id)
})

test("replacing a rejected ID coalesces overlapping requests", async () => {
  const stale = "a".repeat(32)
  const id = "b".repeat(32)
  localStorage.setItem("govig_device_id", stale)
  const fetch = vi.fn<typeof globalThis.fetch>(async () =>
    Response.json({ data: { deviceRegister: { id } } })
  )
  vi.stubGlobal("fetch", fetch)
  const { ensureDeviceId } = await import("./device")

  await expect(ensureDeviceId()).resolves.toBe(stale)
  await expect(
    Promise.all([ensureDeviceId(stale), ensureDeviceId(stale)])
  ).resolves.toEqual([id, id])
  await expect(ensureDeviceId(stale)).resolves.toBe(id)
  expect(fetch).toHaveBeenCalledTimes(1)
  expect(
    new Headers(fetch.mock.calls[0][1]?.headers).get("X-Govig-Device-Id")
  ).toBe(stale)
  expect(localStorage.getItem("govig_device_id")).toBe(id)
})
