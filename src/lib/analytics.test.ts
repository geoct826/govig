import { describe, expect, it } from "vitest"

import { parseAdsConversions } from "./analytics"

describe("parseAdsConversions", () => {
  it("parses event:label pairs", () => {
    expect(parseAdsConversions("signup:abc, purchase : def ")).toEqual({
      signup: "abc",
      purchase: "def",
    })
  })

  it("skips empty and malformed pairs", () => {
    expect(parseAdsConversions(",:bad,ok:label,:miss")).toEqual({
      ok: "label",
    })
  })
})
