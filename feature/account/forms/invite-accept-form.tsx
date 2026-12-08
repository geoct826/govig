import { useMutation } from "urql"

import { AccountForm, formValues } from "./account-form"
import { accountCopy } from "./copy"
import { NameFields, PasswordField } from "./fields"
import { linkToken, MissingToken } from "./link-token"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { openAccessSession } from "@/lib/session"
import { inviteAccept } from "./operations"

export function InviteAcceptForm({ onClose }: { onClose?: () => void }) {
  const [result, accept] = useMutation(inviteAccept)
  const signedIn = Boolean(result.data?.inviteAccept?.accessToken)

  if (!linkToken) {
    return (
      <MissingToken
        title={accountCopy.invite.title}
        description={accountCopy.invite.missing}
        onClose={onClose}
      />
    )
  }

  return (
    <AccountForm
      title={accountCopy.invite.title}
      description={accountCopy.invite.description}
      error={signedIn ? undefined : requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.invite.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void accept({
          input: {
            token: linkToken,
            firstName: value("firstName"),
            lastName: value("lastName"),
            password: value("password"),
          },
        }).then((res) => {
          const session = res.data?.inviteAccept
          openAccessSession(session?.accessToken, session?.refreshToken)
        })
      }}
    >
      <NameFields />
      <PasswordField autoComplete="new-password" />
      {signedIn ? (
        <FormMessage>
          {accountCopy.signedIn}{" "}
          <a href="/govig/account/profile">{accountCopy.profile.link}</a>
        </FormMessage>
      ) : null}
    </AccountForm>
  )
}
