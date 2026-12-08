import { useMutation, useQuery } from "urql"

import {
  AccountCard,
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { PasswordField } from "./fields"
import { linkToken, MissingToken } from "./link-token"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { openAccessSession } from "@/lib/session"
import { emailChangeLink, emailChangeVerify } from "./operations"

export function ChangeForm({ onClose }: { onClose?: () => void }) {
  const [check] = useQuery({
    query: emailChangeLink,
    variables: { token: linkToken },
    pause: !linkToken,
  })
  const [result, verify] = useMutation(emailChangeVerify)
  const signedIn = Boolean(result.data?.emailChangeVerify?.accessToken)

  if (!linkToken) {
    return (
      <MissingToken
        title={accountCopy.change.title}
        description={accountCopy.change.missing}
        onClose={onClose}
      />
    )
  }
  if (check.data?.emailChangeLink === false) {
    return (
      <AccountCard
        title={accountCopy.change.title}
        description={accountCopy.change.missing}
        onClose={onClose}
      >
        <FormMessage tone="error">{accountCopy.linkInvalid}</FormMessage>
        <AccountLinks
          links={[{ href: "/govig/account/forgot", label: accountCopy.links.forgotPassword }]}
        />
      </AccountCard>
    )
  }
  if (check.data?.emailChangeLink !== true) {
    return (
      <AccountCard
        title={accountCopy.change.title}
        description={accountCopy.change.missing}
        onClose={onClose}
      >
        <FormMessage tone="muted">
          {requestError(check.error) || accountCopy.checkingLink}
        </FormMessage>
      </AccountCard>
    )
  }

  return (
    <AccountForm
      title={accountCopy.change.title}
      description={accountCopy.change.description}
      error={signedIn ? undefined : requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.change.submit}
      onClose={onClose}
      footer={
        <AccountLinks
          links={[{ href: "/govig/account/forgot", label: accountCopy.links.forgotPassword }]}
        />
      }
      onSubmit={(event) => {
        const value = formValues(event)
        void verify({
          input: { token: linkToken, password: value("password") },
        }).then((res) => {
          const session = res.data?.emailChangeVerify
          openAccessSession(session?.accessToken, session?.refreshToken)
        })
      }}
    >
      <PasswordField
        label={accountCopy.change.password}
        autoComplete="current-password"
      />
      {signedIn ? (
        <FormMessage>
          {accountCopy.change.confirmed}{" "}
          <a href="/govig/account/profile">{accountCopy.profile.link}</a>
        </FormMessage>
      ) : null}
    </AccountForm>
  )
}
