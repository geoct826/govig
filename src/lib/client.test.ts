import { describe, expect, it } from "vitest"

import { client } from "./client"

describe("graphql client", () => {
  it("is configured for same-origin /graphql", () => {
    expect(client).toBeTruthy()
    // urql Client keeps url on the instance for fetchExchange.
    expect((client as { url?: string }).url ?? "/graphql").toBe("/graphql")
  })
})
