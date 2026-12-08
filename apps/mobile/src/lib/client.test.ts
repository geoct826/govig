import { parse } from "graphql"
import { afterEach, expect, test, vi } from "vitest"

import { createProductClient, warmAccessToken } from "./client"

const session = vi.hoisted(() => ({
  access: "",
  refresh: "",
  generation: 0,
}))

const device = vi.hoisted(() => ({
  read: vi.fn(async () => ""),
  ensure: vi.fn<(rejectedId?: string) => Promise<string>>(),
}))

vi.mock("./device", () => ({
  getStoredDeviceId: device.read,
  ensureDeviceId: device.ensure,
  deviceIdHeader: (id: string) => (id ? { "X-Govig-Device-Id": id } : {}),
}))

vi.mock("./session", () => ({
  accessTokenExpired: () => false,
  clearSession: async () => {
    session.access = ""
    session.refresh = ""
    session.generation++
  },
  getAccessToken: () => session.access,
  getRefreshToken: () => session.refresh,
  getSessionGeneration: () => session.generation,
  hydrateRefreshToken: async () => session.refresh,
  isInvalidTokenError: (error?: { graphQLErrors?: { message: string }[] }) =>
    error?.graphQLErrors?.some(({ message }) => message === "invalid token"),
  replaceTokens: async (access: string, refresh: string) => {
    session.access = access
    session.refresh = refresh
  },
}))

vi.mock("../operations", async () => {
  const { parse } = await import("graphql")
  return {
    sessionRefreshMutation: parse(
      "mutation SessionRefresh { sessionRefresh { accessToken refreshToken } }"
    ),
  }
})

afterEach(() => {
  vi.unstubAllGlobals()
  device.read.mockReset()
  device.ensure.mockReset()
  session.access = ""
  session.refresh = ""
  session.generation++
})

test("session warmup and the auth exchange share the same rotation", async () => {
  const client = createProductClient()
  session.refresh = "original"
  let resolveRefresh!: (response: Response) => void
  const refresh = new Promise<Response>((resolve) => {
    resolveRefresh = resolve
  })
  const fetch = vi.fn((_input: unknown, init?: RequestInit) => {
    if (String(init?.body).includes("SessionRefresh")) return refresh
    return Promise.resolve(
      Response.json({ data: { person: { email: "person@example.test" } } })
    )
  })
  vi.stubGlobal("fetch", fetch)
  const first = warmAccessToken()
  const second = warmAccessToken()
  const person = client
    .query<{ person: { email: string } }>(
      parse("query Person { person { email } }"),
      {},
      { requestPolicy: "network-only" }
    )
    .toPromise()
  await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(1))
  resolveRefresh(
    Response.json({
      data: {
        sessionRefresh: { accessToken: "access", refreshToken: "rotated" },
      },
    })
  )
  expect(await Promise.all([first, second])).toEqual([true, true])
  expect((await person).data?.person.email).toBe("person@example.test")
  expect(
    fetch.mock.calls.filter(([, init]) =>
      String(init?.body).includes("SessionRefresh")
    )
  ).toHaveLength(1)
  expect(session.refresh).toBe("rotated")
  expect(device.ensure).not.toHaveBeenCalled()
})

test("a service error keeps the refresh token and a rejection clears it", async () => {
  const client = createProductClient()
  session.refresh = "original"
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(
      Response.json({ errors: [{ message: "temporarily unavailable" }] })
    )
    .mockResolvedValueOnce(Response.json({ data: { sitePagesNav: [] } }))
    .mockResolvedValueOnce(
      Response.json({
        data: { sessionRefresh: { accessToken: "", refreshToken: "" } },
      })
    )
  vi.stubGlobal("fetch", fetch)
  await expect(warmAccessToken()).rejects.toThrow("Could not refresh")
  expect(session.refresh).toBe("original")
  const nav = await client
    .query(
      parse("query SitePagesNav { sitePagesNav { slug } }"),
      {},
      { requestPolicy: "network-only" }
    )
    .toPromise()
  expect(nav.data).toEqual({ sitePagesNav: [] })
  expect(device.ensure).not.toHaveBeenCalled()
  await expect(warmAccessToken()).resolves.toBe(false)
  expect(session.refresh).toBe("")
})

const codeRequest = parse(
  "mutation SessionCodeRequest { sessionCodeRequest { accepted } }"
)

test("an OTP request can retry a failed registration without reloading", async () => {
  const client = createProductClient()
  device.ensure
    .mockRejectedValueOnce(new Error("Registration unavailable"))
    .mockResolvedValueOnce("registered")
  const fetch = vi.fn(async () =>
    Response.json({ data: { sessionCodeRequest: { accepted: true } } })
  )
  vi.stubGlobal("fetch", fetch)

  expect(
    (await client.mutation(codeRequest, {}).toPromise()).error?.networkError
      ?.message
  ).toBe("Registration unavailable")
  expect(fetch).not.toHaveBeenCalled()
  expect(
    (await client.mutation(codeRequest, {}).toPromise()).error
  ).toBeUndefined()
  expect(device.ensure).toHaveBeenCalledTimes(2)
  expect(fetch).toHaveBeenCalledTimes(1)
})

test.each(["auth.otp_limited", "auth.device_unknown"])(
  "OTP recovery only retries the unknown device response, once (%s)",
  async (code) => {
    const client = createProductClient()
    device.ensure
      .mockResolvedValueOnce("old")
      .mockResolvedValueOnce("replacement")
    const fetch = vi.fn<typeof globalThis.fetch>(async () =>
      Response.json({ errors: [{ message: "Rejected", extensions: { code } }] })
    )
    vi.stubGlobal("fetch", fetch)

    const result = await client.mutation(codeRequest, {}).toPromise()

    expect(result.error?.graphQLErrors[0]?.extensions.code).toBe(code)
    const sentIds = fetch.mock.calls.map(([, init]) =>
      new Headers(init?.headers).get("X-Govig-Device-Id")
    )
    if (code === "auth.device_unknown") {
      expect(sentIds).toEqual(["old", "replacement"])
      expect(device.ensure.mock.calls).toEqual([[], ["old"]])
    } else {
      expect(sentIds).toEqual(["old"])
      expect(device.ensure.mock.calls).toEqual([[]])
    }
  }
)
