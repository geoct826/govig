import { useMutation } from "urql"

import {
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { EmailField, PasswordField } from "./fields"
import { requestError } from "@/lib/graphql-error"
import { openAccessSession } from "@/lib/session"
import { sessionLogin } from "./operations"

export function SignInForm({ onClose, onSuccess }: { onClose: () => void; onSuccess: () => void }) {
  const [result, signIn] = useMutation(sessionLogin)

  return (
    <AccountForm
      title={accountCopy.signIn.title}
      description={accountCopy.signIn.description}
      error={requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.signIn.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void signIn({
          input: { email: value("email"), password: value("password") },
        }).then((res) => {
          const session = res.data?.sessionLogin
          if (openAccessSession(session?.accessToken, session?.refreshToken)) {
            onSuccess()
          }
        })
      }}
      footer={
        <AccountLinks
          links={[
            { href: "/govig/account/register", label: accountCopy.links.register },
            { href: "/govig/account/forgot", label: accountCopy.links.forgotPassword },
          ]}
        />
      }
    >
      <EmailField />
      <PasswordField autoComplete="current-password" />
    </AccountForm>
  )
}
