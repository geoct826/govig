import { graphql } from "@/gql"

export const personQuery = graphql(`
  query Person {
    person {
      email
      firstName
      lastName
    }
  }
`)

export const emailVerification = graphql(`
  query EmailVerification($token: String!) {
    emailVerification(token: $token)
  }
`)

export const emailChangeLink = graphql(`
  query EmailChangeLink($token: String!) {
    emailChangeLink(token: $token)
  }
`)

export const sessionLogin = graphql(`
  mutation SessionLogin($input: SessionInput!) {
    sessionLogin(input: $input) {
      accessToken
      refreshToken
    }
  }
`)

export const sessionDelete = graphql(`
  mutation SessionDelete($refreshToken: String) {
    sessionDelete(refreshToken: $refreshToken)
  }
`)

export const personRegister = graphql(`
  mutation PersonRegister($input: PersonRegisterInput!) {
    personRegister(input: $input) {
      accepted
    }
  }
`)

export const personUpdate = graphql(`
  mutation PersonUpdate($input: PersonUpdateInput!) {
    personUpdate(input: $input) {
      firstName
      lastName
    }
  }
`)

export const emailVerify = graphql(`
  mutation EmailVerify($input: EmailVerifyInput!) {
    emailVerify(input: $input) {
      accessToken
      refreshToken
    }
  }
`)

export const personRegisterRestart = graphql(`
  mutation PersonRegisterRestart($input: RegisterRestartInput!) {
    personRegisterRestart(input: $input) {
      accepted
    }
  }
`)

export const emailVerificationResend = graphql(`
  mutation EmailVerificationResend($input: EmailInput!) {
    emailVerificationResend(input: $input) {
      accepted
    }
  }
`)

export const emailChange = graphql(`
  mutation EmailChange($input: EmailChangeInput!) {
    emailChange(input: $input) {
      accepted
    }
  }
`)

export const emailChangeVerify = graphql(`
  mutation EmailChangeVerify($input: EmailChangeVerifyInput!) {
    emailChangeVerify(input: $input) {
      accessToken
      refreshToken
    }
  }
`)

export const passwordForget = graphql(`
  mutation PasswordForget($input: PasswordForgetInput!) {
    passwordForget(input: $input) {
      accepted
    }
  }
`)

export const passwordChange = graphql(`
  mutation PasswordChange($input: PasswordChangeInput!) {
    passwordChange(input: $input) {
      accessToken
      refreshToken
    }
  }
`)

export const passwordReset = graphql(`
  mutation PasswordReset($input: PasswordResetInput!) {
    passwordReset(input: $input) {
      accessToken
      refreshToken
    }
  }
`)

export const inviteAccept = graphql(`
  mutation InviteAccept($input: InviteAcceptInput!) {
    inviteAccept(input: $input) {
      accessToken
      refreshToken
    }
  }
`)
