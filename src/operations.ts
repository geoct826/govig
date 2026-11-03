import { graphql } from "@/gql"

export const sessionRefresh = graphql(`
  mutation SessionRefresh {
    sessionRefresh {
      accessToken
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
