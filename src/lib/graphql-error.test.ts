import type { CombinedError } from "urql"
import { describe, expect, it } from "vitest"

import { errorCode, requestError } from "./graphql-error"

function graphqlError(
  message: string,
  extensions?: Record<string, unknown>
): CombinedError {
  return {
    name: "CombinedError",
    message,
    graphQLErrors: [{ message, extensions }],
    networkError: undefined,
    response: undefined,
  } as CombinedError
}

describe("requestError", () => {
  it("prefers the first GraphQL error message", () => {
    expect(requestError(graphqlError("email/password not found"))).toBe(
      "email/password not found"
    )
  })

  it("returns undefined when there is no error", () => {
    expect(requestError(undefined)).toBeUndefined()
  })
})

describe("errorCode", () => {
  it("reads extensions.code when it is a string", () => {
    expect(
      errorCode(graphqlError("denied", { code: "auth.forbidden" }))
    ).toBe("auth.forbidden")
  })

  it("ignores a non-string code", () => {
    expect(errorCode(graphqlError("denied", { code: 403 }))).toBeUndefined()
  })
})
