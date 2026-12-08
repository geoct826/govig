import { graphql } from "@/gql"

export const sessionRefreshMutation = graphql(`
  mutation SessionRefresh($refreshToken: String) {
    sessionRefresh(refreshToken: $refreshToken) {
      userId
      accessToken
      refreshToken
    }
  }
`)

export const sessionCodeRequestMutation = graphql(`
  mutation SessionCodeRequest($input: EmailInput!) {
    sessionCodeRequest(input: $input) {
      accepted
    }
  }
`)

export const sessionCodeVerifyMutation = graphql(`
  mutation SessionCodeVerify($input: SessionCodeVerifyInput!) {
    sessionCodeVerify(input: $input) {
      needsName
      signupToken
      session {
        userId
        accessToken
        refreshToken
      }
    }
  }
`)

export const personCodeCompleteMutation = graphql(`
  mutation PersonCodeComplete($input: PersonCodeCompleteInput!) {
    personCodeComplete(input: $input) {
      userId
      accessToken
      refreshToken
    }
  }
`)

export const signupTokenStatusQuery = graphql(`
  query SignupTokenStatus($token: String!) {
    signupTokenStatus(token: $token) {
      valid
      reason
      expiresAt
    }
  }
`)

export const sessionDeleteMutation = graphql(`
  mutation SessionDelete($refreshToken: String) {
    sessionDelete(refreshToken: $refreshToken)
  }
`)

export const sessionRevokeMutation = graphql(`
  mutation SessionRevoke($sessionId: String!) {
    sessionRevoke(sessionId: $sessionId)
  }
`)

export const sessionsQuery = graphql(`
  query Sessions {
    sessions {
      id
      deviceId
      userAgent
      createdAt
      expiresAt
      current
    }
  }
`)

export const personQuery = graphql(`
  query Person {
    person {
      email
      firstName
      lastName
    }
  }
`)

export const sitePageQuery = graphql(`
  query SitePage($slug: String!) {
    sitePage(slug: $slug) {
      page {
        title
        lead
      }
      blocks {
        id
        kind
        sortOrder
        propsJson
      }
    }
  }
`)

export const sitePagesNavQuery = graphql(`
  query SitePagesNav {
    sitePagesNav {
      slug
      title
      path
      sortOrder
    }
  }
`)
