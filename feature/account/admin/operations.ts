import { graphql } from "@/gql"

export const adminPersonsQuery = graphql(`
  query AdminPersons($limit: Int, $cursor: String) {
    persons(limit: $limit, cursor: $cursor) {
      items {
        email
        firstName
        lastName
        validated
        userId
        scopes {
          model
          permission
        }
      }
      nextCursor
    }
  }
`)

export const adminPersonInvite = graphql(`
  mutation AdminPersonInvite($input: PersonInviteInput!) {
    personInvite(input: $input) {
      accepted
    }
  }
`)

export const adminPersonUpdate = graphql(`
  mutation AdminPersonUpdate($input: PersonUpdateInput!) {
    personUpdate(input: $input) {
      firstName
      lastName
      email
      validated
      userId
    }
  }
`)

export const adminEmailChange = graphql(`
  mutation AdminEmailChange($input: EmailChangeInput!) {
    emailChange(input: $input) {
      accepted
    }
  }
`)

export const adminPasswordForget = graphql(`
  mutation AdminPasswordForget($input: PasswordForgetInput!) {
    passwordForget(input: $input) {
      accepted
    }
  }
`)

export const adminScopeCreate = graphql(`
  mutation AdminScopeCreate($input: ScopeInput!) {
    scopeCreate(input: $input) {
      userId
      model
      permission
    }
  }
`)
