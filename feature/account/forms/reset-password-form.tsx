import { useMutation } from "urql"

import { AccountForm, formValues } from "./account-form"
import { accountCopy } from "./copy"
import { PasswordField } from "./fields"
import { linkToken, MissingToken } from "./link-token"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { openAccessSession } from "@/lib/session"
import { passwordReset } from "./operations"

export function ResetPasswordForm({ onClose }: { onClose?: () => void }) {
  const [result, reset] = useMutation(passwordReset)
  const signedIn = Boolean(result.data?.passwordReset?.accessToken)

  if (!linkToken) {
    return (
      <MissingToken
        title={accountCopy.reset.title}
        description={accountCopy.reset.missing}
        onClose={onClose}
      />
    )
  }

  return (
    <AccountForm
      title={accountCopy.reset.title}
      description={accountCopy.reset.description}
      error={signedIn ? undefined : requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.reset.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void reset({
          input: { token: linkToken, password: value("password") },
        }).then((res) => {
          const session = res.data?.passwordReset
          openAccessSession(session?.accessToken, session?.refreshToken)
        })
      }}
    >
      <PasswordField
        label={accountCopy.newPassword}
        autoComplete="new-password"
      />
      {signedIn ? (
        <FormMessage>
          {accountCopy.passwordUpdated}{" "}
          <a href="/govig/account/profile">{accountCopy.profile.link}</a>
        </FormMessage>
      ) : null}
    </AccountForm>
  )
}
