import { graphql } from "@/gql"

export const sessionRefresh = graphql(`
  mutation SessionRefresh($refreshToken: String) {
    sessionRefresh(refreshToken: $refreshToken) {
      accessToken
      refreshToken
    }
  }
`)

export const sessionPerson = graphql(`
  query SessionPerson {
    person {
      email
    }
  }
`)
