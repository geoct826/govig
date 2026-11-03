import type { CombinedError } from "urql"

export function requestError(error: CombinedError | undefined) {
  return error?.graphQLErrors[0]?.message || error?.message
}

/** GraphQL extensions.code — same string as the server log event when set. */
export function errorCode(error: CombinedError | undefined): string | undefined {
  const code = error?.graphQLErrors[0]?.extensions?.code
  return typeof code === "string" ? code : undefined
}
